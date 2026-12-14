package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Band
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
