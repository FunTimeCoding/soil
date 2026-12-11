//go:build local

package integration

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"testing"
)

func TestPingLoopbackAnswers(t *testing.T) {
	r, e := probe.New(constant.ProbeTimeout).Ping(
		context.Background(),
		constant.LocalhostAddressString,
		2,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "", r.Failure)
	assert.Integer(t, 2, r.Sent)
	assert.Integer(t, 2, r.Received)
	assert.Count(t, 2, r.Milliseconds)
}
