package daemon

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/folder_watcher"
	"github.com/funtimecoding/soil/pkg/gw2/combat_log"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/option"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/service"
	goraiddConstant "github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"path/filepath"
)

func New(
	o *option.Arcdps,
	l *logger.Logger,
	r face.Reporter,
) *Daemon {
	c := o.Raid()
	g := peer.New(goraiddConstant.Identity.Name(), "", c, l, r)
	clock := operation_clock.New(
		constant.SendClock,
		service.New(o.LogPath, c, g, o.Clock, l).SendLogs,
		l,
		r,
		o.Interval,
	)

	return &Daemon{
		raid:  c,
		guard: g,
		clock: clock,
		watcher: folder_watcher.New(
			func(
				_ context.Context,
				v fsnotify.Event,
			) []error {
				if v.Has(fsnotify.Create) &&
					combat_log.Zipped(filepath.Base(v.Name)) {
					clock.Wake()
				}

				return nil
			},
			[]string{o.LogPath},
			l,
			r,
		),
	}
}
