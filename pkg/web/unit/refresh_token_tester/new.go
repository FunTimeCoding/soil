package refresh_token_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"golang.org/x/oauth2"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	gate := flow_tester.New(t)
	c := gate.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	signed := gate.ExchangeCode(
		c.ClientIdentifier,
		"",
		gate.Authorize(c.ClientIdentifier, "http://127.0.0.1:43123/callback"),
	)

	return &Tester{
		t:    t,
		Gate: gate,
		Store: mock_token_store.New(
			t,
			&oauth2.Token{RefreshToken: signed.RefreshToken},
		),
	}
}
