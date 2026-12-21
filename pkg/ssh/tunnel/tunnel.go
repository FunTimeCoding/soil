package tunnel

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/ssh"
	"sync"
)

type Tunnel struct {
	client *ssh.Client
	target string
	scope  *cancel_scope.Scope
	group  sync.WaitGroup
}
