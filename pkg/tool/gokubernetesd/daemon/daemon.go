package daemon

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/service"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database         *gorm.DB
	clusters         map[string]*cluster_client.Client
	guards           map[string]*peer.Guard
	forwards         *forward_supervisor.Supervisor
	applicationClock *operation_clock.Clock
	service          *service.Service
	modelContext     *model_context.Server
	closeOnce        sync.Once
}
