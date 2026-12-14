package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/constant"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/option"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/server"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/service"
)

func New(
	o *option.Jellyfin,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	c := o.Source()
	g := peer.New(constant.JellyfinPeer, c.Address(), c, l, r)
	s := service.New(c, g)
	result := &Daemon{
		client:       c,
		guard:        g,
		service:      s,
		modelContext: model_context.New(s, r, t, l),
	}
	result.server = server.New(result.service, r, t)

	return result
}
