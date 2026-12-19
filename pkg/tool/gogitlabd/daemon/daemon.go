package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/service"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/web"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	inventory    *instance.Inventory
	pool         *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[gitlabFace.GitLabClient]]
	selection    *selection.Selection
	service      *service.Service
	modelContext *model_context.Server
	web          *web.Server
	refresh      *operation_clock.Clock
	database     *gorm.DB
	connector    face.Client
	rosterGuard  *peer.Guard
	clocks       []*operation_clock.Clock
	closeOnce    sync.Once
}
