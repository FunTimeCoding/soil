package guard

import "net/http"

func (g *Mux) SessionOrOpen(
	pattern string,
	serve http.HandlerFunc,
) {
	if g.HasSession() {
		g.Session(pattern, serve)

		return
	}

	g.Open(pattern, serve)
}
