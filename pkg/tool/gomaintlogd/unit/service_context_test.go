package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"testing"
)

func TestCancelledCallerAddsNoEntry(t *testing.T) {
	o := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(
		t,
		o.Service.Add(x, service_tester.Sample()),
		context.Canceled,
	)
	count, e := o.Service.Count(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, count)
}
