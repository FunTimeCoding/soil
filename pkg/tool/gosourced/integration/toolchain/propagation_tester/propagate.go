package propagation_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
)

func (o *Tester) Propagate(
	a *addition.Parameter,
	dryRun bool,
	scope ...string,
) *output.Results {
	o.t.Helper()
	result, e := o.Symbol.PropagateParameters(
		o.t.Context(),
		o.Directory,
		[]*addition.Parameter{a},
		nil,
		package_scope.New(scope...),
		dryRun,
	)
	assert.NoError(o.t, e)

	return result
}
