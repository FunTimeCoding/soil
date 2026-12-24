package decision_queue_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Clear(
	identifier uint,
	line string,
	heard string,
) {
	o.t.Helper()
	assert.NoError(o.t, o.Service.Clear(o.t.Context(), identifier, line, heard))
}
