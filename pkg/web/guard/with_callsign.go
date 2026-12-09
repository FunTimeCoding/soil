package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard/callsign_key"
	"net/http"
)

func withCallsign(q *http.Request) *http.Request {
	callsign := q.Header.Get(constant.ClaudeSessionHeader)

	if callsign == "" {
		return q
	}

	return q.WithContext(
		context.WithValue(q.Context(), callsign_key.Key{}, callsign),
	)
}
