package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/habitica/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/option"
	"testing"
)

type Server struct {
	Source   *mock_client.Client
	Reporter *memory.Memory
	option   *option.Habitica
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
