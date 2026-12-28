package module_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
)

func (o *Tester) BrokenPackage(
	directory string,
	name string,
	imported string,
	use string,
) {
	o.t.Helper()
	header := ""

	if imported != "" {
		header = fmt.Sprintf("import %q\n\n", imported)
	}

	system_tester.New(o.t).Write(
		directory,
		fmt.Sprintf("pkg/%s/%s.go", name, name),
		fmt.Sprintf(
			"package %s\n\n%sfunc Broken() {\n\tundefinedCall()\n%s}\n",
			name,
			header,
			use,
		),
	)
}
