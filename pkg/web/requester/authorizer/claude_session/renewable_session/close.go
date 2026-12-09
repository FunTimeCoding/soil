package renewable_session

import "github.com/funtimecoding/soil/pkg/face"

func (a *Authorizer) Close() {
	if c, okay := a.session.(face.Closer); okay {
		c.Close()
	}
}
