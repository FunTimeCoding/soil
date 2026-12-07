package check_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"path/filepath"
)

func (o *Tester) PathsModule() string {
	o.t.Helper()
	root, e := filepath.EvalSymlinks(o.t.TempDir())
	assert.FatalOnError(o.t, e)
	testutil.WriteModFile(o.t, root, "example")
	system_tester.New(o.t).Write(
		root,
		"pkg/response/note.go",
		"package response\n\nfunc Note() int {\n\tbravo := 1\n\treturn bravo\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/clean.go",
		"package response\n\nfunc Clean() int {\n\treturn 1\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/types.go",
		"package response\n\ntype LinkResponse struct {\n\tName string\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/shout.go",
		"package response\n\nimport strings \"strings\"\n\nfunc Shout(s string) string {\n\treturn strings.ToUpper(s)\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/dir_name.go",
		"package response\n\nfunc dirName() string {\n\treturn \"alfa\"\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/caller.go",
		"package response\n\nfunc Caller() string {\n\treturn dirName()\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/letter/use.go",
		"package letter\n\ntype Router struct{}\n\nfunc Use(h *Router) *Router {\n\treturn h\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/letter/zorblax.go",
		"package letter\n\nfunc Zorblax() int {\n\treturn 1\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/echo/echo.go",
		"// Package echo narrates the obvious.\npackage echo\n\nfunc Echo() int {\n\treturn 1\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"doc/bravo.md",
		"# Bravo\n\nSee `example.org/charlie` for more.\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/naming/types.go",
		"package naming\n\ntype Hotel struct {\n\tName string\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/naming/clean.go",
		"package naming\n\nfunc Clean() int {\n\treturn 1\n}\n",
	)
	system_tester.New(o.t).Write(
		root,
		"pkg/response/testdata/golf.go",
		"package golf\n",
	)
	system_tester.New(o.t).Write(
		root,
		"doc/alfa.md",
		"# Alfa\n\nBravo charlie delta echo foxtrot golf hotel india juliett kilo lima mike november oscar papa.\n",
	)

	return root
}
