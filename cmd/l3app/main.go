// Command l3app is the SFOS L3 check's sample app: the image the sandbox's
// build signs (sfos-l3-build.yml) and SFOS verifies before it promotes a
// release. It serves /readyz and the sum of the numbers in ?n=1,2,3 on
// port 9898, and sends its logs and spans over OTLP when
// OTEL_EXPORTER_OTLP_ENDPOINT is set (otlp.go).
package main

import (
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	calc "example.com/sfosl3"
)

func main() {
	start := time.Now()
	defer func() {
		if p := recover(); p != nil {
			msg := fmt.Sprintf("panic: %v", p)
			tel.Log("FATAL", msg, "exception.type", "panic", "exception.message", fmt.Sprint(p), "exception.stacktrace", string(debug.Stack()))
			tel.Span(Span{Name: "startup", Start: start, End: time.Now(), Err: msg})
			os.Exit(2)
		}
	}()
	if err := setup(); err != nil {
		tel.Log("FATAL", "startup failed", "error", err.Error())
		tel.Span(Span{Name: "startup", Start: start, End: time.Now(), Err: err.Error()})
		os.Exit(1)
	}
	tel.Span(Span{Name: "startup", Start: start, End: time.Now()})
	tel.Log("INFO", "listening", "addr", ":9898")
	if err := http.ListenAndServe(":9898", nil); err != nil {
		tel.Log("FATAL", "server stopped", "error", err.Error())
		os.Exit(1)
	}
}

// cacheMB sizes the prefix-sum cache warmed at startup; L3_CACHE_MB
// overrides it. No handler reads the cache, so it is off by default: a
// 160 MiB default got the pod OOMKilled at startup under its 96Mi limit.
const cacheMB = 0

// prefix holds the sums of 0..i, so a range's sum is one subtraction.
var prefix []int64

// warm fills the prefix-sum cache before the server takes traffic.
func warm() error {
	mb := cacheMB
	if v := os.Getenv("L3_CACHE_MB"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("L3_CACHE_MB: %q is not a size in MiB", v)
		}
		mb = n
	}
	prefix = make([]int64, mb<<20/8)
	for i := 1; i < len(prefix); i++ {
		prefix[i] = prefix[i-1] + int64(i)
	}
	tel.Log("INFO", "cache warmed", "entries", len(prefix))
	return nil
}

// setup warms the cache and registers the handlers.
func setup() error {
	if err := warm(); err != nil {
		return err
	}
	http.HandleFunc("/readyz", traced("/readyz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") }))
	http.HandleFunc("/", traced("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, calc.Sum(numbers(r.URL.Query().Get("n"))))
	}))
	return nil
}

// numbers parses "1,2,3", skipping what is not a number.
func numbers(s string) []int {
	var xs []int
	for _, f := range strings.Split(s, ",") {
		if x, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			xs = append(xs, x)
		}
	}
	return xs
}
