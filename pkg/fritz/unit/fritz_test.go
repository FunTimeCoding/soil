package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/fritz"
	"github.com/funtimecoding/soil/pkg/fritz/constant"
	"github.com/funtimecoding/soil/pkg/fritz/unit/fritz_server"
	"net/http"
	"testing"
)

func TestDeviceReadsInformation(t *testing.T) {
	c := fritz.New(
		fritz_server.New(t, http.StatusOK, constant.FixtureDevice),
		"alfa",
		"secret",
	)
	t.Cleanup(c.Close)
	d, e := c.Device(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "FRITZ!Box 7590", d.Model)
	assert.String(t, "154.08.01", d.Software)
	assert.Integer(t, 86400, d.UpTimeSeconds)
}

func TestFaultNamesItsCode(t *testing.T) {
	c := fritz.New(
		fritz_server.New(
			t,
			http.StatusInternalServerError,
			constant.FixtureFault,
		),
		"alfa",
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.Device(t.Context())
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "fault 401 (Invalid Action)", e.Error())
}

func TestRefusedDialIsConnectionFailure(t *testing.T) {
	c := fritz.New("http://127.0.0.1:1", "alfa", "secret")
	t.Cleanup(c.Close)
	_, e := c.Device(t.Context())
	var f *connection.Failure
	assert.True(t, errors.As(e, &f))
}
