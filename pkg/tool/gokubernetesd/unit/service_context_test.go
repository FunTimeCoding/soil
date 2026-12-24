package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"testing"
)

func TestCancelledCallerMutesNothing(t *testing.T) {
	s := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	e := s.Service().MuteEvent(x, "DNSConfigForming", "", "")
	assert.Count(t, 0, s.MuteRules())
	assert.ErrorIs(t, e, context.Canceled)
}
