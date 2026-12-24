package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) AddLabel(
	sessionIdentifier string,
	key string,
	value string,
) string {
	result, e := o.Label.AddLabel(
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
