package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"testing"
)

func TestPingCountOutsideRangeRefused(t *testing.T) {
	_, e := probe.New(constant.ProbeTimeout).Ping(
		context.Background(),
		constant.LocalhostAddressString,
		11,
	)
	assert.True(t, validation.Is(e))
}

func TestPingUnresolvableHostFailure(t *testing.T) {
	r, e := probe.New(constant.ProbeTimeout).Ping(
		context.Background(),
		"nonexistent.invalid",
		1,
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, r.Sent)
	assert.StringContains(t, "nonexistent.invalid", r.Failure)
}
