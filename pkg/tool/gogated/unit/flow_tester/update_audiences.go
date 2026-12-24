package flow_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) UpdateAudiences(
	clientIdentifier string,
	audiences ...string,
) {
	o.t.Helper()
	_, e := o.server.Service().UpdateClient(
		o.t.Context(),
		clientIdentifier,
		nil,
		nil,
		nil,
		nil,
		"",
		audiences,
	)
	assert.NoError(o.t, e)
}
