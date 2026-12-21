package discord_server

import "net/http"

func (s *Server) heldSelf(
	w http.ResponseWriter,
	_ *http.Request,
) {
	s.asked <- struct{}{}
	<-s.release
	answer(w, http.StatusOK, &userPayload{Identifier: 7, Username: "bravo"})
}
