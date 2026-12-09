package claude_session

import "github.com/funtimecoding/soil/pkg/web/face"

type Authorizer struct {
	callsign string
	inner    face.Authorizer
}
