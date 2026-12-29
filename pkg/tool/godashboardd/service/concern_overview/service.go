package concern_overview

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/peer"
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"sync"
)

type Service struct {
	prometheus metric.PrometheusClient
	guard      *peer.Guard
	concern    face.ConcernClient
	notifier   *notifier.Notifier
	mutex      sync.RWMutex
	board      *concern_board.Board
}
