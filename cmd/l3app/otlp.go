package main

// A minimal OpenTelemetry exporter over OTLP/HTTP JSON, standard library
// only, so the image and its SBOM stay dependency-free: logs and spans go
// to $OTEL_EXPORTER_OTLP_ENDPOINT (e.g. http://lgtm.observability:4318)
// as service $OTEL_SERVICE_NAME, with $OTEL_RESOURCE_ATTRIBUTES. Without
// an endpoint nothing is sent. Every record is also written to stderr.

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type otlp struct {
	endpoint string
	resource map[string]any
	client   *http.Client
}

var tel = newOTLP()

func newOTLP() *otlp {
	o := &otlp{endpoint: strings.TrimRight(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), "/"), client: &http.Client{Timeout: 2 * time.Second}}
	attrs := []map[string]any{attr("service.name", or(os.Getenv("OTEL_SERVICE_NAME"), "l3app"))}
	for _, kv := range strings.Split(os.Getenv("OTEL_RESOURCE_ATTRIBUTES"), ",") {
		if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
			attrs = append(attrs, attr(strings.TrimSpace(k), strings.TrimSpace(v)))
		}
	}
	o.resource = map[string]any{"attributes": attrs}
	return o
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func attr(k string, v any) map[string]any {
	switch x := v.(type) {
	case int:
		return map[string]any{"key": k, "value": map[string]any{"intValue": strconv.Itoa(x)}}
	default:
		return map[string]any{"key": k, "value": map[string]any{"stringValue": fmt.Sprint(x)}}
	}
}

func nanos(t time.Time) string { return strconv.FormatInt(t.UnixNano(), 10) }

func randID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (o *otlp) post(path string, body any) {
	if o.endpoint == "" {
		return
	}
	b, _ := json.Marshal(body)
	resp, err := o.client.Post(o.endpoint+path, "application/json", bytes.NewReader(b))
	if err != nil {
		fmt.Fprintf(os.Stderr, "otlp %s: %v\n", path, err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		fmt.Fprintf(os.Stderr, "otlp %s: HTTP %d\n", path, resp.StatusCode)
	}
}

var severity = map[string]int{"DEBUG": 5, "INFO": 9, "WARN": 13, "ERROR": 17, "FATAL": 21}

// Log sends one log record (level INFO, WARN, ERROR or FATAL) and writes it
// to stderr.
func (o *otlp) Log(level, msg string, kv ...any) {
	fmt.Fprintf(os.Stderr, "%s %s %s", time.Now().UTC().Format(time.RFC3339), level, msg)
	attrs := []map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		fmt.Fprintf(os.Stderr, " %v=%v", kv[i], kv[i+1])
		attrs = append(attrs, attr(fmt.Sprint(kv[i]), kv[i+1]))
	}
	fmt.Fprintln(os.Stderr)
	rec := map[string]any{"timeUnixNano": nanos(time.Now()), "severityText": level, "severityNumber": severity[level],
		"body": map[string]any{"stringValue": msg}, "attributes": attrs}
	o.post("/v1/logs", map[string]any{"resourceLogs": []any{map[string]any{"resource": o.resource,
		"scopeLogs": []any{map[string]any{"scope": map[string]any{"name": "l3app"}, "logRecords": []any{rec}}}}}})
}

// Span is one finished server span.
type Span struct {
	Name       string
	Start, End time.Time
	Err        string
	Attrs      map[string]any
}

// Span sends one server span; Err set marks it failed.
func (o *otlp) Span(s Span) {
	attrs := []map[string]any{}
	for k, v := range s.Attrs {
		attrs = append(attrs, attr(k, v))
	}
	status := map[string]any{"code": 1}
	events := []any{}
	if s.Err != "" {
		status = map[string]any{"code": 2, "message": s.Err}
		events = []any{map[string]any{"name": "exception", "timeUnixNano": nanos(s.End),
			"attributes": []map[string]any{attr("exception.message", s.Err)}}}
	}
	sp := map[string]any{"traceId": randID(16), "spanId": randID(8), "name": s.Name, "kind": 2,
		"startTimeUnixNano": nanos(s.Start), "endTimeUnixNano": nanos(s.End), "attributes": attrs, "status": status, "events": events}
	o.post("/v1/traces", map[string]any{"resourceSpans": []any{map[string]any{"resource": o.resource,
		"scopeSpans": []any{map[string]any{"scope": map[string]any{"name": "l3app"}, "spans": []any{sp}}}}}})
}

// traced wraps a handler in a server span.
func traced(route string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &status{ResponseWriter: w, code: 200}
		h(rw, r)
		s := Span{Name: r.Method + " " + route, Start: start, End: time.Now(),
			Attrs: map[string]any{"http.route": route, "http.response.status_code": rw.code}}
		if rw.code >= 500 {
			s.Err = http.StatusText(rw.code)
		}
		go tel.Span(s)
	}
}

type status struct {
	http.ResponseWriter
	code int
}

func (s *status) WriteHeader(code int) { s.code = code; s.ResponseWriter.WriteHeader(code) }
