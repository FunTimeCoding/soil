package browser_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (b *Tester) FirstTab() string {
	b.t.Helper()

	if b.tree == nil {
		b.t.Fatal("no daemon served yet")
	}

	contexts, e := b.tree(b.t.Context())
	assert.FatalOnError(b.t, e)

	return contexts[0].Identifier
}
