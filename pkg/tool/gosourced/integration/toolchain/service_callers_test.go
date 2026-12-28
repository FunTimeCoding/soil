package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/callers_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"testing"
)

func TestCallersOfStructByKindAndFunction(t *testing.T) {
	o := callers_tester.New(t).Prepare()
	c, e := o.Reference.Callers(o.Directory, "example/pkg/job", "Job")
	assert.NoError(t, e)
	assert.Strings(
		t,
		[]string{
			"Run 2: production pkg/start Direct 1",
			"Run 2: test pkg/start TestDirect 1",
		},
		callers_tester.Lines(c),
	)
	assert.Strings(t, []string{"idle", "Skip", "Stop"}, c.Uncalled)
	assert.Count(t, 0, c.Embeds)
	assert.Count(t, 0, c.Unloaded)
}

func TestCallersOfInterfaceCountDeclaredMethodsOnly(t *testing.T) {
	o := callers_tester.New(t).Prepare()
	c, e := o.Reference.Callers(o.Directory, "example/pkg/face", "Runner")
	assert.NoError(t, e)
	assert.Strings(
		t,
		[]string{"Run 2: production pkg/start Start 2"},
		callers_tester.Lines(c),
	)
	assert.Strings(t, []string{"Skip"}, c.Uncalled)
	assert.Strings(t, []string{"example/pkg/face.Control"}, c.Embeds)
	d, f := o.Reference.Callers(o.Directory, "example/pkg/face", "Control")
	assert.NoError(t, f)
	assert.Strings(
		t,
		[]string{"Stop 1: production pkg/start Start 1"},
		callers_tester.Lines(d),
	)
}

func TestCallersOfLibraryTypeReachedThroughLibrary(t *testing.T) {
	o := callers_tester.New(t).Prepare()
	c, e := o.Reference.Callers(o.Directory, "os", "Process")
	assert.NoError(t, e)
	assert.Strings(
		t,
		[]string{"Kill 1: production pkg/kill Kill 1"},
		callers_tester.Lines(c),
	)

	for _, name := range c.Uncalled {
		assert.True(t, name[0] >= 'A' && name[0] <= 'Z')
	}
}

func TestCallersNameUnreadPackage(t *testing.T) {
	o := callers_tester.New(t).Prepare()
	module_tester.New(t).BrokenPackage(
		o.Directory,
		"broken",
		"example/pkg/job",
		"\tnew(job.Job).Skip()\n",
	)
	c, e := o.Reference.Callers(o.Directory, "example/pkg/job", "Job")
	assert.NoError(t, e)
	assert.Count(t, 1, c.Unloaded)
	assert.String(t, "example/pkg/broken", c.Unloaded[0].Package)
	assert.StringContains(t, "undefinedCall", c.Unloaded[0].Cause)
	assert.Integer(t, 2, c.Methods[0].Total)
}

func TestCallersOfTypeInBrokenPackageFail(t *testing.T) {
	o := callers_tester.New(t).Prepare()
	module_tester.New(t).BrokenPackage(o.Directory, "job", "", "")
	_, e := o.Reference.Callers(o.Directory, "example/pkg/job", "Job")
	assert.Error(t, e)
	assert.False(t, validation.Is(e))
}

func TestCallersOfUnknownOrFunctionRefused(t *testing.T) {
	o := callers_tester.New(t).Prepare()

	for _, q := range [][2]string{
		{"example/pkg/job", "Missing"},
		{"example/pkg/missing", "Job"},
		{"example/pkg/start", "Start"},
	} {
		_, e := o.Reference.Callers(o.Directory, q[0], q[1])
		assert.True(t, validation.Is(e))
	}
}
