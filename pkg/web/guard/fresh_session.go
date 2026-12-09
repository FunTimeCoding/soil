package guard

import (
	"log"
	"net/http"
	"time"
)

func (g *Mux) FreshSession(
	pattern string,
	within time.Duration,
	serve http.HandlerFunc,
) {
	if g.fresh == nil {
		log.Panicf(
			"guard: fresh session route %s without WithFreshSession",
			pattern,
		)
	}

	g.mux.HandleFunc(pattern, g.fresh(within, serve))
}
