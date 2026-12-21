package login_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogate/login"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"testing"
)

type Tester struct {
	t      *testing.T
	Gate   *flow_tester.Tester
	Store  *mock_token_store.Store
	Client *login.Client
	opened chan string
}
