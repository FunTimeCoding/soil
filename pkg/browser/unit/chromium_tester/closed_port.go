package chromium_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"net"
	"testing"
)

func ClosedPort(t *testing.T) int {
	t.Helper()
	l, e := net.Listen(systemConstant.Transmission, "localhost:0")
	assert.NoError(t, e)
	port := l.Addr().(*net.TCPAddr).Port
	assert.NoError(t, l.Close())

	return port
}
