package revision_tester

import "github.com/funtimecoding/soil/pkg/git/repository_tester"

func (o *Tester) DiffRepository() *repository_tester.Tester {
	o.t.Helper()
	r := repository_tester.New(o.t)
	r.Write("go.mod", "module example.org/root\n")
	r.Write(
		"alfa.go",
		"package alfa\n\nfunc Bravo() int {\n\treturn 1\n}\n\nfunc Charlie() int {\n\treturn 3\n}\n",
	)
	r.Commit(o.t.Context(), "alfa")
	r.Write(
		"alfa.go",
		"package alfa\n\nfunc Bravo() int {\n\treturn 2\n}\n\nfunc Charlie() int {\n\treturn 3\n}\n",
	)
	repository_tester.Command(o.t.Context(), r.Clone, "add", "alfa.go")

	return r
}
