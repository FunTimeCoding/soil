package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/ssh/command"
	"github.com/funtimecoding/soil/pkg/ssh/mock_client/mock_shell"
	"sync"
)

type Client struct {
	mutex       sync.Mutex
	failures    *failure.Failure
	files       map[string][]byte
	directories map[string]bool
	stream      []byte
	Commands    []*command.Command
	Shells      []*mock_shell.Shell
	Closed      int
	Dialed      int
}
