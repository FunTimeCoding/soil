package renewable_session

import "github.com/funtimecoding/soil/pkg/web/face"

func New(
	session face.Authorizer,
	inner face.Renewable,
) *Authorizer {
	return &Authorizer{session: session, inner: inner}
}
