package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/openbao/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Server struct {
	Source   *mock_client.Client
	Reporter *memory.Memory
	Registry *prometheus.Registry
	option   *option.Secret
	daemon   *daemon.Daemon
	served   *model_context_server.Server
	t        *testing.T
}
