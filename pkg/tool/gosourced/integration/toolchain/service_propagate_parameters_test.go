package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/propagation_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"testing"
)

func TestPropagateParametersStopsWhereArgumentFits(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	r := o.Propagate(
		module_tester.ContextParameter("Read", "", 0, "x").
			WithAlternatives("t.Context()"),
		false,
	)
	testutil.AssertBlocked(t, r, 0)
	assert.Strings(
		t,
		[]string{
			"Fetch gains x: no argument fits its call to Load",
			"Load gains x: no argument fits its call to load",
			"Loop gains x: no argument fits its call to Read",
			"Pair gains x: no argument fits its call to Load",
			"load gains x: no argument fits its call to Read",
			"text gains x: no argument fits its call to Load",
		},
		propagation_tester.Propagated(r),
	)
	store := o.Read("pkg/store/store.go")
	assert.StringContains(
		t,
		"func Load(x context.Context, name string) string {\n\treturn load(x, name)",
		store,
	)
	assert.StringContains(t, "return Loop(x, count-1)", store)
	assert.StringContains(
		t,
		`Load(t.Context(), "check")`,
		o.Read("pkg/store/store_test.go"),
	)
	outside := o.Read("pkg/store/outside_test.go")
	assert.StringContains(t, "func text(x context.Context) string {", outside)
	assert.StringContains(t, "\ttext(t.Context())", outside)
	fetcher := o.Read("pkg/fetcher/fetcher.go")
	assert.StringContains(t, "store.Load(x, n)", fetcher)
	assert.StringContains(t, `store.Load(x, "a") + store.Load(x, "b")`, fetcher)
	web := o.Read("pkg/web/web.go")
	assert.StringContains(t, "f.Fetch(x, []string{f.Pair(x)})", web)
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestPropagateParametersPassesCallerParameterOfSameType(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	r := o.Propagate(
		module_tester.ContextParameter("Read", "", 0, "x").
			WithAlternatives("t.Context()"),
		false,
	)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"func Renamed(ctx context.Context) string {\n\treturn store.Load(ctx, \"renamed\")",
		o.Read("pkg/web/web.go"),
	)
}

func TestPropagateParametersKeepsUnrelatedStringApart(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	r := o.Propagate(
		addition.NewParameter(
			"example/pkg/greeting",
			"Greet",
			"",
			"name",
			"string",
			0,
			"name",
		),
		false,
	)
	testutil.AssertBlocked(t, r, 0)
	greeting := o.Read("pkg/greeting/greeting.go")
	assert.StringContains(
		t,
		"func Titled(name string, title string) string {",
		greeting,
	)
	assert.StringContains(t, "return title + Greet(name)", greeting)
}

func TestPropagateParametersAddsParameterNameToArguments(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	r := o.Propagate(
		module_tester.ContextParameter("Read", "", 0, "t.Context()"),
		false,
	)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"return target.Read(x, name)",
		o.Read("pkg/store/store.go"),
	)
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestPropagateParametersDryRunWritesNothing(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r := o.Propagate(
		module_tester.ContextParameter("Read", "", 0, "x").
			WithAlternatives("t.Context()"),
		true,
	)
	testutil.AssertBlocked(t, r, 0)
	assert.Count(t, 6, propagation_tester.Propagated(r))
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}

func TestPropagateParametersRejectsPackageOutsideScope(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters/src")
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r := o.Propagate(
		module_tester.ContextParameter("Read", "", 0, "x").
			WithAlternatives("t.Context()"),
		false,
		"example/pkg/store/...",
		"example/pkg/store_test",
	)
	assert.Strings(
		t,
		[]string{
			"Load: Fetch cannot gain x: its package is outside the scope",
			"Load: Pair cannot gain x: its package is outside the scope",
			"Load: Pair cannot gain x: its package is outside the scope",
		},
		propagation_tester.Blocked(r),
	)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}

func TestPropagateParametersListsEveryRejection(t *testing.T) {
	o := propagation_tester.New(t, "propagate-parameters-refused/src")
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r := o.Propagate(module_tester.ContextParameter("Read", "", 0, "x"), false)
	assert.Strings(
		t,
		[]string{
			"Name satisfies example/pkg/caller.Namer; its signature cannot change",
			"Read: Generated cannot gain x: its file is generated",
			"Read: TestRead cannot gain x: the test runner calls it",
			"Read: called outside a function, where x cannot be added",
			"Read: init cannot gain x: the runtime calls it",
			"Read: main cannot gain x: the runtime calls it",
			"Read: the caller has 2 parameters of type context.Context",
			"Read: the caller's context.Context parameter is blank; name it with name_parameters",
			"Read: the caller's ctx is shadowed at the call",
			"Valued is used as a value; its signature cannot change",
			"example/pkg/caller.Numbered already has a parameter or result named x",
		},
		propagation_tester.Blocked(r),
	)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}
