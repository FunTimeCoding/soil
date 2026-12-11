package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/daemon"
	"testing"
)

type Server struct {
	Reporter *memory.Memory
	source   *mock_client.Client
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
