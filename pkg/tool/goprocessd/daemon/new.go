package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/procfile"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/server"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/service"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
	"os"
)

func New(
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	entries, e := procfile.Parse(o.ProcfilePath)
	errors.PanicOnError(e)
	v := environment.New(os.Environ())

	if f := v.Load(o.EnvrcPath); f != nil {
		errors.Printf("warning: %s\n", f)
	}

	s := process_supervisor.New(entries, v, o.ProcfilePath, o.EnvrcPath)
	w := service.New(s)

	return &Daemon{
		supervisor:   s,
		service:      w,
		server:       server.New(w, r, t),
		modelContext: model_context.New(w, r, t, l),
	}
}
