package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Lite
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
