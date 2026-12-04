package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/web/authorization/relying_server"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"testing"
)

type Tester struct {
	server    *base.Server
	requester *requester.Requester
	party     *relying_server.Server
	t         *testing.T
}
