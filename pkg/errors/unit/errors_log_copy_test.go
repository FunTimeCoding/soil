package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/log/log_tester"
	"io"
	"net"
	"os"
	"testing"
)

func TestLogCopyIgnoresClosedConnection(t *testing.T) {
	b := log_tester.Capture(t)
	errors.LogCopy(0, net.ErrClosed)
	errors.LogCopy(0, os.ErrClosed)
	errors.LogCopy(0, io.EOF)
	errors.LogCopy(0, nil)
	assert.String(t, "", b.String())
}

func TestLogCopyLogsOtherErrors(t *testing.T) {
	b := log_tester.Capture(t)
	errors.LogCopy(0, os.ErrPermission)
	assert.StringContains(t, "permission denied", b.String())
}
