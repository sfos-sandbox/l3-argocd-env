// Command l3app is the SFOS L3 check's sample app: the image the sandbox's
// build signs (sfos-l3-build.yml) and SFOS verifies before it promotes a
// release. It serves /readyz and the sum of the numbers in ?n=1,2,3 on
// port 9898.
package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	calc "example.com/sfosl3"
)

func main() {
	http.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var xs []int
		for _, s := range strings.Split(r.URL.Query().Get("n"), ",") {
			if x, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				xs = append(xs, x)
			}
		}
		fmt.Fprintln(w, calc.Sum(xs))
	})
	if err := http.ListenAndServe(":9898", nil); err != nil {
		panic(err)
	}
}
