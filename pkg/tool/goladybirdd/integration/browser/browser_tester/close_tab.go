package browser_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (b *Tester) CloseTab(context string) {
	b.t.Helper()

	if b.close == nil {
		b.t.Fatal("no daemon served yet")
	}

	assert.FatalOnError(b.t, b.close(b.t.Context(), context))
}
