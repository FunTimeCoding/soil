package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	historyMigrate "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/migrate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	historyStore "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/migrate"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
)

func New(
	x context.Context,
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	errors.Panic(observability_instance.CheckReads(o.Inventory))
	p := pool.New(o.Inventory, prometheusBuilder(o, l, r))
	a := pool.New(o.Inventory, alertmanagerBuilder(o, l, r))
	k := pool.New(o.Inventory, lokiBuilder(o, l, r))
	dashboards := dashboard_set.New()
	m := metric.New(p, o.Inventory, dashboards, o.Clock)
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	historyMigrate.AutoMigrate(d.WithContext(x))
	known := store.New(d)
	records := historyStore.New(d)
	history := reader.New(records, o.Clock)
	var people observeFace.UserDetail
	var verifier *access_token.Verifier

	if o.Issuer != "" {
		verifier = access_token.New(o.Issuer, constant.Identity.Name())
		people = verifier
	}

	n := notifier.New()
	alerts := alert.New(a, p, o.Clock, people, known)
	var alerting []string
	var ruling []string

	for _, i := range o.Inventory.Instances {
		if i.Alertmanager == nil {
			continue
		}

		alerting = append(alerting, i.Name)

		if i.Prometheus != nil {
			ruling = append(ruling, i.Name)
		}
	}

	logs := log.New(k, o.Clock)
	watch := overview.New(
		alerts,
		m,
		logs,
		alerting,
		ruling,
		n,
		recorder.New(records, prometheusConstant.HistoryRetention),
		o.Clock,
	)
	result := &Daemon{
		inventory:    o.Inventory,
		selection:    selection.New(),
		prometheus:   p,
		alertmanager: a,
		loki:         k,
		metric:       m,
		log:          logs,
		alert:        alerts,
		overview:     watch,
		dashboards:   dashboards,
		web:          web.New(m, alerts, watch, history, n, o.Inventory, r),
		database:     d,
		known:        known,
		verifier:     verifier,
	}
	result.modelContext = model_context.New(
		result.metric,
		result.alert,
		result.log,
		history,
		result.dashboards,
		result.inventory,
		result.selection,
		r,
		t,
		l,
	)

	for k := range o.Inventory.Instances {
		result.addInstance(o, &o.Inventory.Instances[k], l, r)
	}

	if len(alerting) > 0 {
		result.clocks = append(
			result.clocks,
			operation_clock.New(
				constant.AlertPollClock,
				watch.Refresh,
				l,
				r,
				constant.AlertPollInterval,
			),
		)
	}

	result.server = server.New(
		result.dashboards,
		result.metric,
		result.alert,
		result.log,
		watch,
		history,
		result.inventory,
		r,
		t,
	)

	return result
}
