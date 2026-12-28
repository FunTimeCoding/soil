package module_tester

import "github.com/funtimecoding/soil/pkg/system/system_tester"

func (o *Tester) Printer(directory string) {
	o.t.Helper()
	system_tester.New(o.t).Write(
		directory,
		"pkg/printer/print.go",
		"package printer\n\nimport \"fmt\"\n\nfunc Print() {\n\tfmt.Println(\"alfa\")\n}\n",
	)
}
