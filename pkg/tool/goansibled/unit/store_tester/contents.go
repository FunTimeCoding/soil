package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Contents(run uint) []string {
	o.t.Helper()
	lines, e := o.Events.Lines(o.t.Context(), run)
	assert.NoError(o.t, e)
	var result []string

	for _, l := range lines {
		result = append(result, l.Content)
	}

	return result
}
