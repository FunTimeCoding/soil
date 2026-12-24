package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
)

func (o *Tester) Register(sessionIdentifier string) *ensure_result.Result {
	result, e := o.Roster.Register(o.t.Context(), sessionIdentifier)
	assert.NoError(o.t, e)

	return result
}
