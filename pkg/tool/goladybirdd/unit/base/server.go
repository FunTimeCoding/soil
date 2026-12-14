package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/service_tester"
	"testing"
)

type Server struct {
	*service_tester.Tester
	credential bool
	profile    string
	option     *option.Ladybird
	daemon     *daemon.Daemon
	served     *model_context_server.Server
	t          *testing.T
}
