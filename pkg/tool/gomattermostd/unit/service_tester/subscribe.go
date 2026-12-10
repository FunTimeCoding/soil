package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Subscribe(
	root string,
	callsign string,
	alias string,
) {
	o.t.Helper()
	p, e := o.Mattermost.FindPost(o.t.Context(), root)
	assert.FatalOnError(o.t, e)
	_, _, f := o.Service().Subscribe(o.t.Context(), p, callsign, alias, "")
	assert.FatalOnError(o.t, f)
}
