package sign_in_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogate/sign_in"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	gate := flow_tester.New(t)
	gate.PublicClient("gogate", "http://127.0.0.1/callback", "bravo")
	result := &Tester{
		t:      t,
		Gate:   gate,
		Store:  mock_token_store.New(nil),
		opened: make(chan string, 1),
	}
	result.SignIn = sign_in.New(
		gate.Issuer(),
		"gogate",
		t.TempDir(),
		result.Store,
		func(locator string) { result.opened <- locator },
	).WithTrust(gate.Roots())
	t.Cleanup(result.SignIn.Close)

	return result
}
