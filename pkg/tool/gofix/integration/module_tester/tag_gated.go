package module_tester

import "github.com/funtimecoding/soil/pkg/tool/gofix/integration/module_tester/module"

func (o *Tester) TagGated() string {
	o.t.Helper()

	return module.New(o.t, "testmodule").
		File("pkg/errs/errs.go", "package errs\n").
		File(
			"pkg/errs/gated.go",
			"//go:build echo\n\npackage errs\n\nimport \"fmt\"\n\nfunc Gated() {\n\terr := fmt.Errorf(\"gated\")\n\t_ = err\n}\n",
		).
		Directory()
}
