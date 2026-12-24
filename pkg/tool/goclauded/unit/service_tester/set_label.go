package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) SetLabel(
	sessionIdentifier string,
	key string,
	value string,
) string {
	result, e := o.Label.SetLabel(
		o.t.Context(),
		sessionIdentifier,
		"",
		"",
		key,
		value,
	)
	assert.NoError(o.t, e)

	return result
}
