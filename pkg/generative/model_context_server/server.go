package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

type Server struct {
	Port           int
	Lifecycle      *lifecycle.Lifecycle
	User           *signed_user.User
	t              *testing.T
	web            *option.Web
	pool           *pool.Pool
	authentication bool
	callback       string
	signer         *client.Client
	listener       net.Listener
	certificate    *certificate_tester.Certificate
	mounted        face.Mountable
	closed         sync.Once
	shutdown       time.Duration
	writeTimeout   time.Duration
	middleware     []func(http.Handler) http.Handler
}
