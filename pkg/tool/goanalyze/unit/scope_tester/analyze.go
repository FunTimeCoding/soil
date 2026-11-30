package scope_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
)

func (o *Tester) Analyze(a *option.Analyze) *output.Results {
	o.t.Helper()
	result, e := goanalyze.Analyze(a)
	assert.FatalOnError(o.t, e)

	return result
}
