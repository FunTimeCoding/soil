package claude_session

import "github.com/funtimecoding/soil/pkg/face"

func (a *Authorizer) Close() {
	if c, okay := a.inner.(face.Closer); okay {
		c.Close()
	}
}
