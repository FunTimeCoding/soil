package authorizer

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session"
)

func attributed(a face.Authorizer) face.Authorizer {
	callsign := environment.Optional(constant.ClaudeSessionEnvironment)

	if callsign == "" {
		return a
	}

	return claude_session.New(callsign, a)
}
