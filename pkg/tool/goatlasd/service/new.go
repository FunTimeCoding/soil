package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/lease_collector"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"net"
	"time"
)

func New(
	s *store.Store,
	n netbox.Client,
	netboxGuard *peer.Guard,
	collectors []atlas.Collector,
	l *lease_collector.Collector,
	retention time.Duration,
	m *metric.Metric,
) *Service {
	return &Service{
		store:       s,
		netbox:      n,
		netboxGuard: netboxGuard,
		collectors:  collectors,
		lease:       l,
		retention:   retention,
		metric:      m,
		lookup:      net.DefaultResolver.LookupHost,
	}
}
