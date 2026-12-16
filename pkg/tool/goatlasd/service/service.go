package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/collector/lease"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/gazetteer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"sync/atomic"
	"time"
)

type Service struct {
	store           *store.Store
	netbox          netbox.Client
	netboxGuard     *peer.Guard
	collectors      []atlas.Collector
	lease           *lease.Collector
	retention       time.Duration
	metric          *metric.Metric
	gazetteer       atomic.Pointer[gazetteer.Gazetteer]
	dependency      atlas.DependencySource
	dependencyGuard *peer.Guard
	lookup          func(context.Context, string) ([]string, error)
}
