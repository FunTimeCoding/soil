package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument/edit_session"
)

func (o *Tester) EditSession(
	identifier string,
	a *edit_session.Session,
) {
	assert.NoError(o.t, o.Roster.EditSession(o.t.Context(), identifier, a))
}
