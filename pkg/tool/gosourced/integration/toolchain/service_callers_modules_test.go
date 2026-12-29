package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/callers_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/usage_tester"
	"testing"
)

func TestCallersAcrossModulesWithoutModule(t *testing.T) {
	o := callers_tester.New(t).Modules(false)
	c, e := o.Reference.Callers("", "other.test/lib/pkg/job", "Job")
	assert.NoError(t, e)
	assert.Strings(
		t,
		[]string{
			"Run 2: lib internal pkg/job Job.Skip 1",
			"Run 2: user production pkg/caller Call 1",
			"Skip 1: lib production pkg/start Start 1",
		},
		callers_tester.Lines(c),
	)
	assert.Strings(t, []string{"hidden", "Idle"}, c.Uncalled)
}

func TestCallersOfOneModuleHoldOnlyItsCalls(t *testing.T) {
	for _, released := range []bool{false, true} {
		o := callers_tester.New(t).Modules(released)
		c, e := o.Reference.Callers("user", "other.test/lib/pkg/job", "Job")
		assert.NoError(t, e)

		for _, m := range c.Methods {
			for _, k := range m.Callers {
				assert.String(t, "user", k.Module)
				assert.String(t, "pkg/caller", k.Package)
			}

			assert.Integer(t, 1, m.Total)
			assert.False(t, m.Undeclared)
		}
	}
}

func TestCallersMarkMethodWorkingCopyNoLongerDeclares(t *testing.T) {
	o := callers_tester.New(t).Modules(true)
	c, e := o.Reference.Callers("", "other.test/lib/pkg/job", "Job")
	assert.NoError(t, e)
	var undeclared []string

	for _, m := range c.Methods {
		if m.Undeclared {
			undeclared = append(undeclared, m.Name)
		}
	}

	assert.Strings(t, []string{"Gone"}, undeclared)
}

func TestCallersOfTypeOnlyOneModuleReaches(t *testing.T) {
	o := callers_tester.New(t).Modules(false)
	c, e := o.Reference.Callers("", "example/pkg/mine", "Mine")
	assert.NoError(t, e)
	assert.Strings(
		t,
		[]string{"Own 1: user internal pkg/mine Use 1"},
		callers_tester.Lines(c),
	)
	_, f := o.Reference.Callers("", "example/pkg/mine", "Missing")
	assert.True(t, validation.Is(f))
	assert.StringContains(t, "Missing", f.Error())
	_, g := o.Reference.Callers("nobody", "example/pkg/mine", "Mine")
	assert.True(t, not_found.Is(g))
}

func TestUsageCallersHoldOnlyAskedModulesCalls(t *testing.T) {
	o := callers_tester.New(t).Modules(false)
	c, e := o.Usage.Usage(o.Directory, "other.test/lib/pkg/job", "Job")
	assert.NoError(t, e)
	run := usage_tester.New(t).Method(c, "Run")
	assert.Count(t, 1, run.Callers)
	assert.String(
		t,
		"production pkg/caller Call 1",
		usage_tester.CallerLine(run.Callers[0]),
	)
	assert.Strings(
		t,
		[]string{"Run"},
		usage_tester.New(t).Method(c, "Skip").Calls,
	)
}
