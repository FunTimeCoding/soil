package reach_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
)

func (o *Tester) Module() string {
	o.t.Helper()
	directory := o.t.TempDir()
	testutil.WriteModFile(o.t, directory, "example")
	files := system_tester.New(o.t)
	files.Write(
		directory,
		"direct/direct.go",
		"package direct\n\nimport \"os\"\n\nfunc Stop(p *os.Process) {\n\tp.Kill()\n}\n",
	)
	files.Write(
		directory,
		"indirect/indirect.go",
		"package indirect\n\nimport \"os/exec\"\n\nfunc Stop(c *exec.Cmd) {\n\tc.Process.Kill()\n}\n",
	)
	files.Write(
		directory,
		"user/user.go",
		"package user\n\nimport (\n\t\"example/indirect\"\n\t\"os/exec\"\n)\n\nfunc User(c *exec.Cmd) {\n\tindirect.Stop(c)\n}\n",
	)
	files.Write(
		directory,
		"text/text.go",
		"package text\n\nimport \"unicode/utf8\"\n\nfunc Text() int {\n\treturn utf8.RuneCountInString(\"alfa\")\n}\n",
	)
	files.Write(directory, "alone/alone.go", "package alone\n")
	files.Write(
		directory,
		"test/only_test.go",
		"package test\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestStop(t *testing.T) {\n\t_ = exec.Command(\"true\").Process\n}\n",
	)

	return directory
}
