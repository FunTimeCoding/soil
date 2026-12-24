package known_user_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Names(subjects ...string) map[string]string {
	o.t.Helper()
	result, e := o.Store().Names(o.t.Context(), subjects...)
	assert.NoError(o.t, e)

	return result
}
