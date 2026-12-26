package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/option"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/service"
)

func New(
	o *option.Chrome,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Chromium()
	g := peer.New(constant.ChromiumPeer, c.Address(), c, l, r).WithApplication()
	s := service.New(c, g, o.DownloadDirectory)

	return &Daemon{
		chromium:     c,
		guard:        g,
		service:      s,
		modelContext: model_context.New(s, r, t, l),
	}
}
