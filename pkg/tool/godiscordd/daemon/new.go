package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web"
)

func New(
	o *option.Discord,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	d := o.Discord()
	g := peer.New(constant.DiscordPeer, d.Host(), d, l, r)
	v := service.New(d, g)

	return &Daemon{discord: d, guard: g, service: v, web: web.New(v, r)}
}
