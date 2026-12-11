package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"testing"
)

func TestRouteLoopbackSourceAndInterface(t *testing.T) {
	r, e := probe.New(constant.ProbeTimeout).Route(
		context.Background(),
		constant.LocalhostAddressString,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "127.0.0.1", r.Address)
	assert.String(t, "127.0.0.1", r.Source)
	assert.True(t, r.Interface != "")
	assert.String(t, "", r.Failure)
}
