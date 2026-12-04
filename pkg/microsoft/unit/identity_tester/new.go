package identity_tester

import (
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"testing"
)

func New(
	t *testing.T,
	o ...identity_server.Option,
) *Tester {
	t.Helper()
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)

	return &Tester{Server: identity_server.New(t, o...), requester: r, t: t}
}
