package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/peer"
	goatlasdConstant "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/endpoint_observer"
)

func (d *Daemon) addAtlas(
	o *option.Certificate,
	l *logger.Logger,
	r face.Reporter,
	m *metric.Metric,
) {
	d.atlas = o.Atlas()
	d.atlasGuard = peer.New(
		goatlasdConstant.Identity.Name(),
		d.atlas.Address(),
		d.atlas,
		l,
		r,
	)
	d.service.WithAtlas(d.atlas, d.atlasGuard)
	d.endpoints = endpoint_observer.New(
		d.service.Endpoints,
		d.service.CheckEndpoint,
		constant.GaugeInterval,
		l,
		r,
	)
	m.Registry().MustRegister(d.endpoints)
}
