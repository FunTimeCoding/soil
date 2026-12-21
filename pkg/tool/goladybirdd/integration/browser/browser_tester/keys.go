package browser_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (b *Tester) Keys(text string) {
	b.t.Helper()

	if b.typing == nil {
		b.t.Fatal("no daemon served yet")
	}

	contexts, e := b.tree(b.t.Context())
	assert.NoError(b.t, e)
	assert.NoError(b.t, b.typing(b.t.Context(), contexts[0].Identifier, text))
}
