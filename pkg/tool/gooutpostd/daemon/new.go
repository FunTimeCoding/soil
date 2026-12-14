package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	system "github.com/funtimecoding/soil/pkg/system/service"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/server"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/service"
)

func New(
	home string,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	result := &Daemon{service: service.New(system.New(home))}
	result.server = server.New(result.service, r, t)

	return result
}
