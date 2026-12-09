package guard

import "net/http"

func (g *Mux) Token(
	pattern string,
	serve http.HandlerFunc,
) {
	g.guarded(pattern, serve, "")
}
