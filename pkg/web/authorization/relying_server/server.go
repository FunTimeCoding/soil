package relying_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"net"
	"sync"
	"testing"
)

type Server struct {
	Reporter      *memory.Memory
	client        *client.Client
	listener      net.Listener
	served        *model_context_server.Server
	lock          sync.Mutex
	authenticated []*signed_user.User
	failure       error
	t             *testing.T
}
