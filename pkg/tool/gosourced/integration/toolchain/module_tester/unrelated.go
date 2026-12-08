package module_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
)

func (o *Tester) Unrelated(directory string) {
	o.t.Helper()

	for i := range 8 {
		name := fmt.Sprintf("unrelated%d", i)
		system_tester.New(o.t).Write(
			directory,
			fmt.Sprintf("pkg/%s/%s.go", name, name),
			fmt.Sprintf("package %s\n", name),
		)
	}
}
