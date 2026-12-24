package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
)

func (o *Tester) RegisterActive(
	sessionIdentifier string,
) *ensure_result.Result {
	result := o.Register(sessionIdentifier)
	assert.NoError(
		o.t,
		o.Store.Store.UpdateFields(
			o.t.Context(),
			sessionIdentifier,
			map[string]any{"turn_count": 1, "lines": 10},
		),
	)

	return result
}
