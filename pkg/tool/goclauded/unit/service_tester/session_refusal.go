package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) SessionRefusal(identifier string) string {
	o.t.Helper()
	r := o.Store.GetSession(identifier)
	assert.FatalNotNil(o.t, r)
	result, e := o.Session.EmptyRefusal(o.t.Context(), r)
	assert.NoError(o.t, e)
	assert.FatalNotNil(o.t, result)

	return result.Error()
}
