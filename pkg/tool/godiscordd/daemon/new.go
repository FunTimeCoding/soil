package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web"
)

func New(
	o *option.Discord,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := o.Discord()
	g := peer.New(constant.DiscordPeer, d.Host(), d, l, r)
	v := service.New(d, g)

	return &Daemon{
		discord:      d,
		guard:        g,
		service:      v,
		modelContext: model_context.New(v, r, t, l),
		web:          web.New(v, r),
	}
}
