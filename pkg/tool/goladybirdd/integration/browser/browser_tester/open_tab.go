package browser_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (b *Tester) OpenTab() string {
	b.t.Helper()

	if b.create == nil {
		b.t.Fatal("no daemon served yet")
	}

	result, e := b.create(b.t.Context(), false)
	assert.NoError(b.t, e)

	return result
}
