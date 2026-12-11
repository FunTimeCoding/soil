package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
)

func (o *Tester) Usage() ([]*usage.Usage, []*unresolved.Unresolved) {
	o.t.Helper()

	return o.Service().Usage(o.t.Context())
}
