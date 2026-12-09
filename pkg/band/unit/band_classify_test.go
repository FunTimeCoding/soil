package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/unit/band_server"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"net/http"
	"testing"
)

func TestAccessDeniedFaultIsForbidden(t *testing.T) {
	c := band.New(
		band_server.New(
			t,
			http.StatusBadRequest,
			constant.FixtureAccessDeniedFault,
		),
		constant.DefaultUser,
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	assert.True(t, forbidden.Is(e))
}

func TestSenderFaultOfOurOwnEnvelopeIsOursToLookAt(t *testing.T) {
	c := band.New(
		band_server.New(
			t,
			http.StatusBadRequest,
			constant.FixtureInvalidParameterFault,
		),
		constant.DefaultUser,
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	assert.True(t, classify.Reportable(e))
	assert.False(t, validation.Is(e))
}

func TestTimedOutFaultIsUnavailable(t *testing.T) {
	c := band.New(
		band_server.New(
			t,
			http.StatusInternalServerError,
			constant.FixtureTimedOutFault,
		),
		constant.DefaultUser,
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	assert.True(t, unavailable.Is(e))
}

func TestProxysServiceUnavailableIsUnavailable(t *testing.T) {
	c := band.New(
		band_server.New(t, http.StatusServiceUnavailable, ""),
		constant.DefaultUser,
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	assert.True(t, unavailable.Is(e))
}

func TestRefusedCredentialIsOursToLookAt(t *testing.T) {
	c := band.New(
		band_server.New(t, http.StatusUnauthorized, ""),
		constant.DefaultUser,
		"secret",
	)
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	assert.True(t, classify.Reportable(e))
}

func TestRefusedDialIsConnectionFailure(t *testing.T) {
	c := band.New("http://127.0.0.1:1", constant.DefaultUser, "secret")
	t.Cleanup(c.Close)
	_, e := c.PowerState(t.Context())
	var f *connection.Failure
	assert.True(t, errors.As(e, &f))
}
