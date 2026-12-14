package daemon

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/message_worker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web"
	"github.com/funtimecoding/soil/pkg/worker"
	"gorm.io/gorm"
)

type Daemon struct {
	database        *gorm.DB
	client          face.LadybirdClient
	guard           *peer.Guard
	browser         *browser.Service
	whitelist       *whitelist.Service
	modelContext    *model_context.Server
	web             *web.Server
	credential      credentialFace.Client
	credentialGuard *peer.Guard
	messages        *message_worker.Worker
	blanks          *message_worker.Worker
	sweeper         *worker.Worker
	watcher         *worker.Worker
}
