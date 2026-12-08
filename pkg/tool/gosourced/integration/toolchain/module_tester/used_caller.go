package module_tester

import "github.com/funtimecoding/soil/pkg/system/system_tester"

func (o *Tester) UsedCaller(directory string) {
	o.t.Helper()
	system_tester.New(o.t).Write(
		directory,
		"pkg/added/added.go",
		"package added\n\nimport \"example/pkg/target/constant\"\n\nfunc Added() string {\n\treturn constant.Used\n}\n",
	)
}
