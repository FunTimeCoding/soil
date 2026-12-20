package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"testing"
)

func TestAddParametersFamilyReachesReplacingModuleCalls(t *testing.T) {
	library, o := module_tester.New(t).
		ReplacedLibrary("add-parameters-family-replacer")
	r, e := o.Symbol.AddParameters(
		t.Context(),
		library,
		[]*addition.Parameter{
			addition.NewParameter(
				"other.test/lib/worker",
				"Start",
				"Worker",
				"x",
				"context.Context",
				0,
				"x",
			),
		},
		[]string{"context"},
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"func (c *Clock) Start(x context.Context) {}",
		system_tester.New(t).Read(library, "clock/clock.go"),
	)
	runner := o.Read("pkg/runner/runner.go")
	assert.StringContains(
		t,
		"func (r *Runner) Start(x context.Context) {",
		runner,
	)
	assert.StringContains(t, "r.clock.Start(x)", runner)
	tick := o.Read("pkg/use/tick.go")
	assert.StringContains(t, "c.Start(x)", tick)
	assert.StringContains(t, "w.Start(x)", tick)
	rewrite_tester.New(t).Compiles(o.Directory)
}
