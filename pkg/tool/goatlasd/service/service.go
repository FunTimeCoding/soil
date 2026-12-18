package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/collector/dhcp"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host_index"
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
	lease           *dhcp.Collector
	retention       time.Duration
	metric          *metric.Metric
	gazetteer       atomic.Pointer[host_index.Index]
	dependency      atlas.DependencySource
	dependencyGuard *peer.Guard
	lookup          func(context.Context, string) ([]string, error)
}
