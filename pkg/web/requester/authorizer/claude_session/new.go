package claude_session

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session/renewable_session"
)

func New(
	callsign string,
	inner face.Authorizer,
) face.Authorizer {
	a := &Authorizer{callsign: callsign, inner: inner}

	if r, okay := inner.(face.Renewable); okay {
		return renewable_session.New(a, r)
	}

	return a
}
