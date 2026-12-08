package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestFindReferencesSeesPackageAddedSinceLastCall(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	_, before, e := o.Reference.FindReferences(
		o.Directory,
		"example/pkg/target/constant",
		"Used",
		"",
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, before.Total)
	module_tester.New(t).UsedCaller(o.Directory)
	_, after, f := o.Reference.FindReferences(
		o.Directory,
		"example/pkg/target/constant",
		"Used",
		"",
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, 2, after.Total)
}

func TestMatchPatternSeesPackageAddedSinceLastCall(t *testing.T) {
	o := service_tester.New(t, service_tester.WithFixture("pattern/src"))
	module_tester.New(t).Unrelated(o.Directory)
	pattern := "func pattern(c *client.Client) {\n\tif c.Ready() {\n\t}\n}"
	_, before, e := o.Pattern.MatchPattern(
		o.Directory,
		"example/pkg/client",
		"Ready",
		"Client",
		pattern,
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 4, before.Total)
	system_tester.New(t).Write(
		o.Directory,
		"pkg/added/added.go",
		"package added\n\nimport \"example/pkg/client\"\n\nfunc Added(c *client.Client) bool {\n\tif c.Ready() {\n\t\treturn true\n\t}\n\n\treturn false\n}\n",
	)
	_, after, f := o.Pattern.MatchPattern(
		o.Directory,
		"example/pkg/client",
		"Ready",
		"Client",
		pattern,
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, 5, after.Total)
}

func TestRenameSeesPackageAddedSinceLastCall(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	module_tester.New(t).Unrelated(o.Directory)
	_, _, e := o.Reference.FindReferences(
		o.Directory,
		"example/pkg/target/constant",
		"Used",
		"",
	)
	assert.FatalOnError(t, e)
	module_tester.New(t).UsedCaller(o.Directory)
	r, f := o.Symbol.Rename(
		t.Context(),
		o.Directory,
		"example/pkg/target/constant",
		"Used",
		"Applied",
		"",
		false,
	)
	assert.FatalOnError(t, f)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"return constant.Applied",
		o.Read("pkg/added/added.go"),
	)
}
