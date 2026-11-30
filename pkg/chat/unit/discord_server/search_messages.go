package discord_server

import (
	"net/http"
	"strings"
)

func (s *Server) searchMessages(
	w http.ResponseWriter,
	q *http.Request,
) {
	content := q.URL.Query().Get("content")
	s.mutex.Lock()
	result := &searchPayload{Messages: [][]*messagePayload{}}

	for _, messages := range s.messages {
		for _, m := range messages {
			if strings.Contains(m.Content, content) {
				result.Messages = append(result.Messages, []*messagePayload{m})
			}
		}
	}

	s.mutex.Unlock()
	result.TotalResults = len(result.Messages)
	answer(w, http.StatusOK, result)
}
