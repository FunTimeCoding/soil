package daemon

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/worker/reply_consumer"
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
	messages        *reply_consumer.Consumer
	blanks          *reply_consumer.Consumer
	sweeper         *operation_clock.Clock
	watcher         *operation_clock.Clock
}
