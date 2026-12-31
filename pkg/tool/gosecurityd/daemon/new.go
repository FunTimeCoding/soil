package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/external/tracker_source"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/option"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/debian"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation_concern"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/vulnerability"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/web"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"path/filepath"
)

func New(
	x context.Context,
	o *option.Security,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	m := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(m.WithContext(x))
	n := o.NationalDatabase()
	ng := peer.New(
		constant.NationalDatabasePeer,
		vulnerabilityConstant.NationalDatabaseHost,
		n,
		l,
		r,
	)
	s := o.SecurityTracker()
	sg := peer.New(
		constant.SecurityTrackerPeer,
		vulnerabilityConstant.DebianHost,
		s,
		l,
		r,
	)
	e := o.ExtendedTracker()
	eg := peer.New(
		constant.ExtendedTrackerPeer,
		vulnerabilityConstant.FreexianHost,
		e,
		l,
		r,
	)
	v := vulnerability.New(n, ng)
	d := debian.New(
		tracker_source.New(
			s,
			sg,
			o.Clock,
			filepath.Join(o.CacheDirectory, constant.DebianCache),
			true,
			constant.SupportedReleases...,
		),
		tracker_source.New(
			e,
			eg,
			o.Clock,
			filepath.Join(o.CacheDirectory, constant.ExtendedCache),
			false,
			constant.ExtendedReleases...,
		),
	)
	st := store.New(m)
	f := flag.New(st, v)
	c := score.New(st, n, ng, o.Clock)
	y := system.New(
		st,
		d,
		c,
		o.Clock,
		o.SnapshotMaximumAge,
		o.TrackerMaximumAge,
	)
	w := remediation.New(y, f)
	k := remediation_concern.New(w, y, start_time_store.New(m), o.Clock, o.Page)
	result := &Daemon{
		database:         m,
		nationalDatabase: n,
		nationalGuard:    ng,
		securityTracker:  s,
		trackerGuard:     sg,
		extendedTracker:  e,
		extendedGuard:    eg,
		vulnerability:    v,
		debian:           d,
		flag:             f,
		system:           y,
		score:            c,
		remediation:      w,
		concern:          k,
		modelContext:     model_context.New(v, d, f, y, c, w, r, t, l),
		web:              web.New(v, d, f, overview.New(f, d), y, c, w, r),
		clock: operation_clock.New(
			constant.RefreshClock,
			d.Refresh,
			l,
			r,
			constant.RefreshInterval),
		scoreClock: operation_clock.New(
			constant.ScoreSyncClock,
			c.Sync,
			l,
			r,
			constant.ScoreInterval),
		concernClock: operation_clock.New(
			constant.RemediationConcernClock,
			k.Refresh,
			l,
			r,
			constant.RemediationInterval).
			WithPace(k.Interval),
	}

	if o.Ansible != nil {
		result.connectFeed(o.Ansible(), l, r)
		result.modelContext.WithFeed(result.feed)
	}

	result.server = server.New(
		result.vulnerability,
		result.debian,
		result.flag,
		result.system,
		result.score,
		result.remediation,
		r,
		t,
	).WithFeed(result.feed)

	return result
}
