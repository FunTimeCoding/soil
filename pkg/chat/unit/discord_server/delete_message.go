package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"net/http"
	"slices"
)

func (s *Server) deleteMessage(
	w http.ResponseWriter,
	q *http.Request,
) {
	channel := snowflake.MustParse(q.PathValue("channel"))
	message := snowflake.MustParse(q.PathValue("message"))
	s.mutex.Lock()
	defer s.mutex.Unlock()
	messages := s.messages[channel]

	for i, m := range messages {
		if m.Identifier == message {
			s.messages[channel] = slices.Delete(messages, i, i+1)
			s.deleted = append(s.deleted, message)
			w.WriteHeader(http.StatusNoContent)

			return
		}
	}

	answer(
		w,
		http.StatusNotFound,
		&refusalPayload{Message: "Unknown Message", Code: 10008},
	)
}
