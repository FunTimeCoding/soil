package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	prometheus "github.com/funtimecoding/soil/pkg/prometheus/face"
	"time"
)

func New(
	s *store.Store,
	a prometheus.AlertmanagerClient,
	g *peer.Guard,
	retention time.Duration,
	clock func() time.Time,
	n face.EventNotifier,
) *Service {
	return &Service{
		recorder:     recorder.New(s, retention),
		reader:       reader.New(s, clock),
		alertmanager: a,
		guard:        g,
		clock:        clock,
		notifier:     n,
	}
}
