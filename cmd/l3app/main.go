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

// setup registers the handlers.
func setup() error {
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
