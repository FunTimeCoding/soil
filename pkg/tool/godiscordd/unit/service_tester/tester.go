package service_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	"testing"
)

type Tester struct {
	Discord  *mock_client.Client
	Reporter *memory.Memory
	option   *option.Discord
	service  *service.Service
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
