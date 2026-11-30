package discord_server

import "net/http"

func (s *Server) addReaction(
	w http.ResponseWriter,
	q *http.Request,
) {
	s.mutex.Lock()
	s.reactions = append(s.reactions, q.URL.EscapedPath())
	s.mutex.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
