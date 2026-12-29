package daemon

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	kubernetes "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	nextcloud "github.com/funtimecoding/soil/pkg/nextcloud/face"
	"github.com/funtimecoding/soil/pkg/peer"
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	concern "github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/server"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/link_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/web"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database        *gorm.DB
	prometheus      metric.PrometheusClient
	prometheusGuard *peer.Guard
	argocd          kubernetes.ArgocdClient
	argocdGuard     *peer.Guard
	usage           nextcloud.UsageClient
	usageGuard      *peer.Guard
	notifier        *notifier.Notifier
	service         *link_board.Service
	concern         concern.ConcernClient
	overview        *concern_overview.Service
	server          *server.Server
	web             *web.Server
	logger          *logger.Logger
	reporter        face.Reporter
	closeOnce       sync.Once
}
