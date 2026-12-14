package base

import (
	"github.com/funtimecoding/soil/pkg/directory/face"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gogated/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gogated/option"
	"github.com/funtimecoding/soil/pkg/tool/gogated/service"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"gorm.io/gorm"
	"net"
	"testing"
	"time"
)

type Server struct {
	Reporter    *memory.Memory
	directory   face.DirectoryClient
	clock       func() time.Time
	litePath    string
	port        int
	listener    net.Listener
	certificate *certificate_tester.Certificate
	option      *option.Option
	daemon      *daemon.Daemon
	database    *gorm.DB
	store       *store.Store
	service     *service.Service
	served      *model_context_server.Server
	t           *testing.T
}
