package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestAddParametersToInterfaceMethodChangesItsFamily(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family/src"),
	)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext("t.Context()")},
		nil,
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"Start(x context.Context)",
		o.Read("pkg/worker/worker.go"),
	)
	assert.StringContains(
		t,
		"func (c *Clock) Start(x context.Context) {}",
		o.Read("pkg/clock/clock.go"),
	)
	runner := o.Read("pkg/runner/runner.go")
	assert.StringContains(
		t,
		"func (r *Runner) Start(x context.Context) {",
		runner,
	)
	assert.StringContains(t, "r.clock.Start(x)", runner)
	assert.StringContains(
		t,
		"func (w *Worker) Start(x context.Context) {",
		o.Read("pkg/mock/mock.go"),
	)
	assert.StringContains(t, "w.Start(x)", o.Read("pkg/use/run.go"))
	assert.StringContains(t, "w.Start(t.Context())", o.Read("pkg/use/check.go"))
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestAddParametersToInterfaceMethodListsFamilyBeforeWriting(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family/src"),
	)
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext("t.Context()")},
		nil,
		true,
	)
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		[]string{
			"func (*example/pkg/clock.Clock).Start()",
			"func (*example/pkg/mock.Worker).Start()",
			"func (*example/pkg/runner.Runner).Start()",
			"func (example/pkg/worker.Worker).Start()",
		},
		rewrite_tester.FamilyMembers(r),
	)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}

func TestAddParametersRefusesCallWhereNoAlternativeResolves(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family-refused/src"),
	)
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext("t.Context()")},
		nil,
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlockedContains(
		t,
		r,
		"argument t.Context() does not resolve",
	)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}

func TestAddParametersRefusesGeneratedFamilyMember(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family-generated/src"),
	)
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext()},
		nil,
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlockedContains(t, r, "generated")
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}
