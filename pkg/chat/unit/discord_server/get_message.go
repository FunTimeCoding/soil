package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"net/http"
)

func (s *Server) getMessage(
	w http.ResponseWriter,
	q *http.Request,
) {
	channel := snowflake.MustParse(q.PathValue("channel"))
	message := snowflake.MustParse(q.PathValue("message"))
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, m := range s.messages[channel] {
		if m.Identifier == message {
			answer(w, http.StatusOK, m)

			return
		}
	}

	answer(
		w,
		http.StatusNotFound,
		&refusalPayload{Message: "Unknown Message", Code: 10008},
	)
}
