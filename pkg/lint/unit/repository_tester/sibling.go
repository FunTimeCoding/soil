package repository_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/repository"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"path/filepath"
)

func (o *Tester) Sibling() (*repository.Repository, string) {
	o.t.Helper()
	parent := o.t.TempDir()
	root := filepath.Join(parent, constant.FixtureRootName)
	sibling := filepath.Join(parent, "bravo")
	system_tester.New(o.t).Write(
		root,
		"go.mod",
		"module example.org/alfa\n\nrequire example.org/bravo v1.0.0\n",
	)
	system_tester.New(o.t).Write(root, "doc/a.md", "# A\n")
	system_tester.New(o.t).Write(
		sibling,
		"pkg/charlie/charlie.go",
		"package charlie\n\nconst Charlie = \"delta echo\"\n",
	)
	system.MakeDirectory(filepath.Join(sibling, "pkg/empty"))
	system_tester.New(o.t).Write(sibling, ".gitignore", "scratch/\n")

	for path, name := range map[string]string{
		"pkg/charlie/unit/charlie_test.go": "TestCharlieKept",
		".hidden/hidden_test.go":           "TestHiddenSkipped",
		"scratch/scratch_test.go":          "TestScratchSkipped",
	} {
		system_tester.New(o.t).Write(
			sibling,
			path,
			fmt.Sprintf("package unit\n\nfunc %s(t *testing.T) {}\n", name),
		)
	}

	repo, _ := lint.Walk(root, option.New("", false))

	return repo, sibling
}
