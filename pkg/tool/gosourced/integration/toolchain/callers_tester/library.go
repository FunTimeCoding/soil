package callers_tester

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
)

func (o *Tester) library(extra string) string {
	o.t.Helper()
	directory := o.t.TempDir()
	files := system_tester.New(o.t)
	files.Write(directory, "go.mod", "module other.test/lib\n\ngo 1.26.3\n")
	files.Write(
		directory,
		"pkg/job/job.go",
		join.Empty(
			"package job\n\ntype Job struct{}\n\nfunc (j *Job) Run() {}\n\nfunc (j *Job) Skip() {\n\tj.Run()\n}\n\nfunc (j *Job) Idle() {}\n\nfunc (j *Job) hidden() {}\n",
			extra,
		),
	)
	files.Write(
		directory,
		"pkg/start/start.go",
		"package start\n\nimport \"other.test/lib/pkg/job\"\n\nfunc Start(j *job.Job) {\n\tj.Skip()\n}\n",
	)

	return directory
}
