package store_tester

import (
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
)

func (o *Tester) Indexed() (*store_tester.Tester, *ollama.Client) {
	o.t.Helper()
	c := o.client()

	return store_tester.New(o.t, store_tester.WithSearchFixture()), c
}
