package sign_in_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogate/sign_in"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"testing"
)

type Tester struct {
	t      *testing.T
	Gate   *flow_tester.Tester
	Store  *mock_token_store.Store
	SignIn *sign_in.SignIn
	opened chan string
}
