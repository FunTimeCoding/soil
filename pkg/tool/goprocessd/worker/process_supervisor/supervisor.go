package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/shell_environment"
	"sync"
)

type Supervisor struct {
	processes    []*child_process.Process
	maxNameWidth int
	environment  *shell_environment.Environment
	procfilePath string
	envrcPath    string
	running      int
	waveActive   bool
	countMutex   sync.Mutex
	processMutex sync.RWMutex
	commandMutex sync.Mutex
	waveMutex    sync.Mutex
	allDone      chan struct{}
	scope        *cancel_scope.Scope
}
