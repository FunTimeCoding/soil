package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/client"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"os"
	"strconv"
	"testing"
)

func TestUntrustedClientReachesSelfSignedServer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithSecure(),
		upstream_server.WithStatus(http.StatusNoContent),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(constant.HostEnvironment, host)
	t.Setenv(constant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(constant.TokenEnvironment, "alfa")
	t.Setenv(constant.InsecureEnvironment, "")
	assert.NoError(t, os.Unsetenv(constant.InsecureEnvironment))
	t.Setenv(constant.UntrustedEnvironment, "1")
	c := client.NewEnvironment()
	t.Cleanup(c.Close)
	assert.NoError(t, c.Reachable(t.Context()))
	assert.Integer(t, 1, s.Count())
}

func TestTrustedClientRefusesSelfSignedServer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithSecure(),
		upstream_server.WithStatus(http.StatusNoContent),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(constant.HostEnvironment, host)
	t.Setenv(constant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(constant.TokenEnvironment, "alfa")
	t.Setenv(constant.InsecureEnvironment, "")
	assert.NoError(t, os.Unsetenv(constant.InsecureEnvironment))
	t.Setenv(constant.UntrustedEnvironment, "")
	assert.NoError(t, os.Unsetenv(constant.UntrustedEnvironment))
	c := client.NewEnvironment()
	t.Cleanup(c.Close)
	assert.Error(t, c.Reachable(t.Context()))
	assert.Integer(t, 0, s.Count())
}
