package trace_tester

import "github.com/funtimecoding/soil/pkg/web/guard"

func (o *Tester) Serve(setup func(*guard.Mux)) int {
	o.t.Helper()

	return o.ServeContext(o.t.Context(), setup)
}
