package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/option"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/stopper"
	"github.com/prometheus/client_golang/prometheus"
	"path/filepath"
	"time"
)

func New(
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	start := time.Now()
	m := o.Memory()
	q := o.Query()
	result := &Daemon{
		database: lite.New(l, o.LitePath),
		searchDatabase: connection.New(
			l,
			filepath.Join(filepath.Dir(o.LitePath), constant.SearchIndexFile),
		),
		memoryPeer:  m,
		memoryGuard: peer.New(constant.MemoryPeer, m.Address(), m, l, r),
		query:       q,
		queryGuard:  peer.New(constant.QueryPeer, q.Address(), q, l, r),
		stop:        stopper.New(),
		logger:      l,
	}

	if o.MonitorUsage {
		result.browser = o.Browser()
	}

	if o.UtilizationFallback {
		u := o.Utilization()
		result.utilization = u
		result.utilizationGuard = peer.New(
			constant.UtilizationPeer,
			generativeConstant.AnthropicServiceHost,
			u,
			l,
			r,
		)
	}

	result.build(o, l, r, t, y)
	result.startup.Prepare()
	l.Structured(constant.DaemonStarted, "elapsed", time.Since(start).Seconds())
	result.server = server.New(
		result.roster,
		result.session,
		result.label,
		result.message,
		result.cruise,
		result.event,
		result.transcript,
		result.usage,
		result.search,
		result.logger,
		r,
		t,
		o.ChannelHold,
	)

	return result
}
