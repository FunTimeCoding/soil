package console_tester

import "github.com/funtimecoding/soil/pkg/tool/goclaude"

func (o *Tester) Reserve(resumed string) string {
	o.t.Helper()

	return goclaude.RunReserve(o.t.Context(), o.client, resumed)
}
