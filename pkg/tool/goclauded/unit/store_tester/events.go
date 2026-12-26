package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
)

func (o *Tester) Events(q *event_query.Query) []event.Event {
	result, e := o.Store.Events(o.t.Context(), q)
	assert.NoError(o.t, e)

	return result
}
