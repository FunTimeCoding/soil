package daemon

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/shell_environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/server"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/service"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
	"os"
)

func New(
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	entries, e := procfile_entry.Parse(o.ProcfilePath)
	errors.Panic(e)
	v := shell_environment.New(os.Environ())
	s := process_supervisor.New(entries, v, o.ProcfilePath, o.EnvrcPath)
	w := service.New(s)

	return &Daemon{
		supervisor:   s,
		service:      w,
		server:       server.New(w, r, t),
		modelContext: model_context.New(w, r, t, l),
	}
}
