package browser_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (b *Tester) Keys(text string) {
	b.t.Helper()

	if b.typing == nil {
		b.t.Fatal("no daemon served yet")
	}

	contexts, e := b.tree()
	assert.FatalOnError(b.t, e)
	assert.FatalOnError(b.t, b.typing(contexts[0].Identifier, text))
}
