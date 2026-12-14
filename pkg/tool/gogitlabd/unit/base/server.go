package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	option *option.Gitlab
	daemon *daemon.Daemon
	served *model_context_server.Server
	t      *testing.T
}
