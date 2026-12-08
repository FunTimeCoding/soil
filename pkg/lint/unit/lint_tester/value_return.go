package lint_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/value_return"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
)

func (o *Tester) ValueReturn() *output.Results {
	o.t.Helper()
	p, results := testutil.LoadTestPackage(o.t, "testdata/src/example")
	value_return.Check(p, results, load_source.New(nil, p))

	return results
}
