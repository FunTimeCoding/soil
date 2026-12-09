package renewable_session

import "github.com/funtimecoding/soil/pkg/web/face"

type Authorizer struct {
	session face.Authorizer
	inner   face.Renewable
}
