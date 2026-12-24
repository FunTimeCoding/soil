package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
)

func TestCancelledCallerWritesNoMark(t *testing.T) {
	s := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(
		t,
		s.Store.CreateMark(x, mark.New(time.Now(), "alfa", "")),
		context.Canceled,
	)
	count, e := s.Store.MarkCount(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, count)
}
