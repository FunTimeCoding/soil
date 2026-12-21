package kind_tester

import "github.com/funtimecoding/soil/pkg/system/system_tester"

func (o *Tester) TestImportingModule() string {
	o.t.Helper()
	directory := o.t.TempDir()
	system_tester.New(o.t).Write(
		directory,
		"go.mod",
		"module example\n\ngo 1.22\n",
	)
	system_tester.New(o.t).Write(
		directory,
		"one/one.go",
		"package one\n\nfunc One() int {\n\treturn 1\n}\n",
	)
	system_tester.New(o.t).Write(
		directory,
		"one/one_test.go",
		"package one\n\nimport (\n\t\"container/list\"\n\t\"testing\"\n)\n\nfunc TestOne(t *testing.T) {\n\tlist.New()\n}\n",
	)
	system_tester.New(o.t).Write(
		directory,
		"unit/unit_test.go",
		"package unit\n\nimport (\n\t\"container/ring\"\n\t\"testing\"\n)\n\nfunc TestUnit(t *testing.T) {\n\tring.New(1)\n}\n",
	)

	return directory
}
