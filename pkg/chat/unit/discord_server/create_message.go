package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	"io"
	"net/http"
)

func (s *Server) createMessage(
	w http.ResponseWriter,
	q *http.Request,
) {
	channel := snowflake.MustParse(q.PathValue("channel"))
	body, e := io.ReadAll(q.Body)
	errors.PanicOnError(e)
	var create messagePayload
	notation.MustDecodeBytes(body, &create, false)
	s.mutex.Lock()
	s.sequence++
	create.Identifier = s.sequence
	create.Channel = channel
	s.messages[channel] = append(s.messages[channel], &create)
	s.created = append(s.created, string(body))
	s.mutex.Unlock()
	answer(w, http.StatusOK, &create)
}
