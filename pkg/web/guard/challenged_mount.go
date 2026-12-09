package guard

import "net/http"

func (g *Mux) ChallengedMount(
	pattern string,
	serve http.Handler,
	challenge string,
) {
	g.guarded(pattern, serve.ServeHTTP, challenge)
}
