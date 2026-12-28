package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/option"
	"time"
)

func (o *Tester) Daemon() *daemon.Daemon {
	o.t.Helper()
	p := option.New()
	p.LogPath = o.Logs
	p.Interval = time.Hour
	p.Raid = o.client
	result := daemon.New(p, logger.New(o.t.Context()), o.Reporter)
	o.t.Cleanup(result.Close)

	return result
}
