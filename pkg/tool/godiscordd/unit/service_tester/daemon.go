package service_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
)

func (o *Tester) Daemon() *daemon.Daemon {
	o.t.Helper()

	if o.daemon != nil {
		return o.daemon
	}

	p := option.New()
	p.Discord = func() face.DiscordClient { return o.Discord }
	o.daemon = daemon.New(p, logger.New(o.t.Context()), o.Reporter)
	o.t.Cleanup(o.daemon.Close)

	return o.daemon
}
