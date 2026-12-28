package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestFindReferencesOfLibrarySymbol(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	module_tester.New(t).Printer(o.Directory)
	r, references, e := o.Reference.FindReferences(
		o.Directory,
		"fmt",
		"Println",
		"",
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.FatalNotNil(t, references)
	assert.Integer(t, 1, references.Total)
	assert.String(t, "pkg/printer/print.go", references.Locations[0].File)
	assert.Count(t, 0, references.Unloaded)
}

func TestFindReferencesOfUnknownLibrarySymbolRefused(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	module_tester.New(t).Printer(o.Directory)
	r, references, e := o.Reference.FindReferences(
		o.Directory,
		"fmt",
		"Missing",
		"",
	)
	assert.NoError(t, e)
	assert.Nil(t, references)
	testutil.AssertBlockedContains(t, r, "Missing")
}

func TestFindReferencesOfLibrarySymbolNamesBrokenPackage(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	files := module_tester.New(t)
	files.Printer(o.Directory)
	files.BrokenPackage(
		o.Directory,
		"broken",
		"fmt",
		"\tfmt.Println(\"bravo\")\n",
	)
	_, references, e := o.Reference.FindReferences(
		o.Directory,
		"fmt",
		"Println",
		"",
	)
	assert.NoError(t, e)
	assert.FatalNotNil(t, references)
	assert.Integer(t, 1, references.Total)
	assert.Count(t, 1, references.Unloaded)
	assert.String(t, "example/pkg/broken", references.Unloaded[0].Package)
}

func TestFindReferencesNamesUnreadPackageInReach(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	files := module_tester.New(t)
	files.BrokenPackage(
		o.Directory,
		"broken",
		"example/pkg/target/constant",
		"\t_ = constant.Used\n",
	)
	files.BrokenPackage(o.Directory, "stranger", "", "")
	_, references, e := o.Reference.FindReferences(
		o.Directory,
		"example/pkg/target/constant",
		"Used",
		"",
	)
	assert.NoError(t, e)
	assert.FatalNotNil(t, references)
	assert.Integer(t, 1, references.Total)
	assert.Count(t, 1, references.Unloaded)
	assert.String(t, "example/pkg/broken", references.Unloaded[0].Package)
	assert.StringContains(t, "undefinedCall", references.Unloaded[0].Cause)
}

func TestFileReferencesNamesUnreadPackageInReach(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	files := module_tester.New(t)
	files.BrokenPackage(
		o.Directory,
		"broken",
		"example/pkg/target/constant",
		"\t_ = constant.Used\n",
	)
	files.BrokenPackage(o.Directory, "stranger", "", "")
	_, references, e := o.Reference.FileReferences(
		o.Directory,
		"example/pkg/target/constant",
		"pkg/target/constant/constant.go",
	)
	assert.NoError(t, e)
	assert.FatalNotNil(t, references)
	assert.Count(t, 1, references.Unloaded)
	assert.String(t, "example/pkg/broken", references.Unloaded[0].Package)
}

func TestMatchPatternCountsCallReachedThroughLibrary(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("find-references/src"),
	)
	module_tester.New(t).Unrelated(o.Directory)
	files := system_tester.New(t)
	files.Write(
		o.Directory,
		"pkg/direct/stop.go",
		"package direct\n\nimport \"os\"\n\nfunc Stop(p *os.Process) {\n\tp.Kill()\n}\n",
	)
	files.Write(
		o.Directory,
		"pkg/indirect/stop.go",
		"package indirect\n\nimport \"os/exec\"\n\nfunc Stop(c *exec.Cmd) {\n\tc.Process.Kill()\n}\n",
	)
	r, match, e := o.Pattern.MatchPattern(
		o.Directory,
		"os",
		"Kill",
		"Process",
		"func pattern(p *os.Process) { p.Kill() }",
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.FatalNotNil(t, match)
	assert.Integer(t, 2, match.Total)
}
