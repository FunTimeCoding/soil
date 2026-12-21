package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
	"golang.org/x/sys/unix"
	"os"
	"testing"
)

func TestGroupAlreadyGoneCountsAsExited(t *testing.T) {
	assert.True(t, child_process.Exited(unix.ESRCH))
	assert.True(t, child_process.Exited(fmt.Errorf("getpgid: %w", unix.ESRCH)))
	assert.True(t, child_process.Exited(os.ErrProcessDone))
}

func TestAnotherSignalFailureIsNotExited(t *testing.T) {
	assert.False(t, child_process.Exited(unix.EPERM))
}
