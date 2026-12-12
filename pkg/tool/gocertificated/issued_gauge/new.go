package issued_gauge

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
	"github.com/funtimecoding/soil/pkg/worker"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	live func() ([]record.Record, error),
	interval time.Duration,
	l *logger.Logger,
	y *prometheus.Registry,
	r face.Reporter,
) *Gauge {
	result := &Gauge{
		live: live,
		expiry: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: constant.IssuedMetric,
				Help: constant.IssuedHelp,
			},
			[]string{
				constant.SerialLabel,
				constant.SubjectLabel,
				constant.AuthorityLabel,
				constant.KindLabel,
			},
		),
	}
	y.MustRegister(result.expiry)
	result.clock = worker.New(result.tick, l, r, interval)

	return result
}
