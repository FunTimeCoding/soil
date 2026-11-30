package discord_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	"io"
	"net/http"
)

func (s *Server) openDirect(
	w http.ResponseWriter,
	q *http.Request,
) {
	body, e := io.ReadAll(q.Body)
	errors.PanicOnError(e)
	var open directPayload
	notation.MustDecodeBytes(body, &open, false)
	answer(
		w,
		http.StatusOK,
		&channelPayload{Identifier: open.Recipient + 1, Type: 1},
	)
}
