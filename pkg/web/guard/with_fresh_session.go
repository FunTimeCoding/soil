package guard

import (
	"net/http"
	"time"
)

func (g *Mux) WithFreshSession(
	fresh func(time.Duration, http.HandlerFunc) http.HandlerFunc,
) *Mux {
	g.fresh = fresh

	return g
}
