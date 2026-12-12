package overview

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
)

func New(
	a *alert.Service,
	instances []string,
	n face.EventNotifier,
) *Service {
	return &Service{
		alert:     a,
		instances: instances,
		notifier:  n,
		current:   overview.New(),
	}
}
