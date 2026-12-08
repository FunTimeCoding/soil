package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocheck"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestCheckSeesChangeAnotherCallRefreshed(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(
		root,
		"go.mod",
		"module alfa.test\n\ngo 1.26.3\n",
	)
	system_tester.New(t).Write(root, "alfa/alfa.go", "package alfa\n")
	system_tester.New(t).Write(
		root,
		"doc/alfa.md",
		"# Alfa\n\nSee `doc/bravo.md`.\n",
	)
	i := inventory.New()
	i.Add("alfa", root)
	s := service_tester.New(
		t,
		service_tester.WithDirectory(root),
		service_tester.WithInventory(i),
	)
	check := func() string {
		o := option.New()
		o.Root = root

		return testutil.CaptureStdout(
			func() {
				r, e := s.Check.Check(t.Context(), o)
				assert.FatalOnError(t, e)
				gocheck.Print(r, false)
			},
		)
	}
	assert.StringContains(
		t,
		"doc/alfa.md:3: Referenced path does not exist",
		check(),
	)
	system_tester.New(t).Write(root, "doc/bravo.md", "# Bravo\n")
	s.Workspace.Refresh()
	assert.StringNotContains(t, "doc/alfa.md:3", check())
}
