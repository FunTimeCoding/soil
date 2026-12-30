package option

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_client"
	"github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
)

func New() *Dashboard {
	return &Dashboard{
		Authorization: client.NewEnvironment,
		Concern:       func() face.ConcernClient { return concern_client.New() },
	}
}
