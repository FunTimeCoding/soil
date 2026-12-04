package identity_tester

import (
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"testing"
)

type Tester struct {
	Server    *identity_server.Server
	requester *requester.Requester
	t         *testing.T
}
