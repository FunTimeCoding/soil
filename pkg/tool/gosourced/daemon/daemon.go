package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/check"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/diff"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
	"sync"
)

type Daemon struct {
	memory       face.Client
	guard        *peer.Guard
	usage        *usage.Service
	check        *check.Service
	diff         *diff.Service
	module       *module.Service
	workspace    *workspace.Service
	modelContext *model_context.Server
	closeOnce    sync.Once
	server       *server.Server
}
