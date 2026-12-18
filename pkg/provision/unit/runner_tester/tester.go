package runner_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/apply_call"
	"sync"
	"testing"
)

type Tester struct {
	t              *testing.T
	Runner         *runner.Runner
	Reporter       *memory.Memory
	Runs           *store.Store
	CloneDirectory string
	remote         string
	applied        []*apply_call.Call
	applyDone      <-chan struct{}
	mutex          sync.Mutex
	gate           chan struct{}
	release        sync.Once
}
