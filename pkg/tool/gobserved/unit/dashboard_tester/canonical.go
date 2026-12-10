package dashboard_tester

import "github.com/funtimecoding/soil/pkg/notation"

func (o *Tester) canonical(b []byte) string {
	o.t.Helper()
	var v any
	notation.MustDecodeBytes(b, &v, false)

	return notation.MarshalIndent(v)
}
