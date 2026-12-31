package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric/issue_collector"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/webhook"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database     *gorm.DB
	collector    *issue_collector.Collector
	modelContext *model_context.Server
	web          *web.Server
	webhook      *webhook.Server
	closeOnce    sync.Once
	server       *server.Server
}
