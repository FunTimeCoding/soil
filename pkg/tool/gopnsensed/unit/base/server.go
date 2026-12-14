package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/option"
	"testing"
)

type Server struct {
	Reporter *memory.Memory
	source   *mock_client.Client
	option   *option.Opnsense
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
