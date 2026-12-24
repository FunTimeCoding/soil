package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/service_tester"
	"testing"
)

func TestCancelledCallerReadsNoStatus(t *testing.T) {
	s := service_tester.New(t).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	status, e := s.Status(x)
	assert.Nil(t, status)
	assert.ErrorIs(t, e, context.Canceled)
}
