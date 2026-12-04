package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"net"
	"sync"
)

type Server struct {
	Port      int
	Lifecycle *lifecycle.Lifecycle
	User      *signed_user.User
	pool      *pool.Pool
	signOn    bool
	signer    *client.Client
	listener  net.Listener
	closed    sync.Once
}
