package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/keepass"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/option"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/server"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/service"
	"time"
)

func New(
	o *option.Credential,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	s := service.New(
		keepass.MustNew(o.Database, o.Password),
		o.Database,
		o.Password,
		o.RevealedField,
		time.Now,
		l,
		r,
	)
	result := &Daemon{service: s, modelContext: model_context.New(s, r, t, l)}
	result.server = server.New(result.service, r, t)

	return result
}
