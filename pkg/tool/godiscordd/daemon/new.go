package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
)

func New(
	o *option.Discord,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	d := o.Discord()
	g := peer.New(constant.DiscordPeer, d.Host(), d, l, r)

	return &Daemon{discord: d, guard: g, service: service.New(d, g)}
}
