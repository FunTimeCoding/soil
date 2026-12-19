package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/process"
	"sync"
)

type Supervisor struct {
	processes    []*process.Process
	maxNameWidth int
	environment  *environment.Environment
	procfilePath string
	envrcPath    string
	running      int
	waveActive   bool
	countMutex   sync.Mutex
	processMutex sync.RWMutex
	commandMutex sync.Mutex
	waveMutex    sync.Mutex
	allDone      chan struct{}
}
