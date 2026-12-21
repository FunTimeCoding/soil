package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/relying_server"
	"testing"
)

type Tester struct {
	Provider *identity_server.Server
	Party    *relying_server.Server
	t        *testing.T
}
