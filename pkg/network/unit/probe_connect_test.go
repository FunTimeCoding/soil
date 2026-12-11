package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"github.com/funtimecoding/soil/pkg/network/unit/probe_tester"
	"testing"
)

func TestConnectListeningPortOpen(t *testing.T) {
	port := probe_tester.New(t).OpenPort()
	c, e := probe.New(constant.ProbeTimeout).Connect(
		context.Background(),
		constant.LocalhostAddressString,
		port,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "open", c.State)
	assert.String(t, fmt.Sprintf("127.0.0.1:%d", port), c.Address)
	assert.String(t, "", c.Failure)
}

func TestConnectClosedPortRefused(t *testing.T) {
	c, e := probe.New(constant.ProbeTimeout).Connect(
		context.Background(),
		constant.LocalhostAddressString,
		probe_tester.New(t).ClosedPort(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "refused", c.State)
	assert.StringContains(t, "refused", c.Failure)
}

func TestConnectPortOutsideRangeRefused(t *testing.T) {
	_, e := probe.New(constant.ProbeTimeout).Connect(
		context.Background(),
		constant.LocalhostAddressString,
		70000,
	)
	assert.True(t, validation.Is(e))
}
