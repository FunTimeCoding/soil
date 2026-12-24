package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/postgres/constant"
	"github.com/funtimecoding/soil/pkg/postgres/refusal"
	"github.com/funtimecoding/soil/pkg/postgres/unit/postgres_tester"
	"testing"
)

func TestCancelledCallerQueryIsCallerLeftNotTimeout(t *testing.T) {
	e := refusal.Classify(
		errors.Join(
			context.Canceled,
			postgres_tester.Refused(constant.QueryCanceledCode),
		),
	)
	assert.False(t, timeout.Is(e))
	assert.String(t, "caller_left", classify.Class(e))
}
