package endpoint_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
	"github.com/prometheus/client_golang/prometheus"
	"slices"
	"time"
)

func New(
	list func(context.Context) ([]*served_endpoint.Endpoint, error),
	check func(
		context.Context,
		*served_endpoint.Endpoint,
	) (*certificate_check.Check, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	endpoint := []string{
		constant.TargetLabel,
		constant.PortLabel,
		constant.CertificateLabel,
		constant.CertificateNamespaceLabel,
	}
	result := &Observer{
		list:  list,
		check: check,
		expiry: prometheus.NewDesc(
			constant.ServedMetric,
			constant.ServedHelp,
			append(slices.Clone(endpoint), constant.SerialLabel),
			nil,
		),
		verified: prometheus.NewDesc(
			constant.VerifiedMetric,
			constant.VerifiedHelp,
			endpoint,
			nil,
		),
		answered: prometheus.NewDesc(
			constant.AnsweredMetric,
			constant.AnsweredHelp,
			endpoint,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.EndpointPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
