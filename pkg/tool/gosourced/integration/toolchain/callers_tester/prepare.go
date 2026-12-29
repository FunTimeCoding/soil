package callers_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
)

func (o *Tester) Prepare() *service_tester.Tester {
	o.t.Helper()
	directory := testutil.PrepareTestPackage(
		o.t,
		service_tester.ServiceTestdata("find-references/src"),
	)
	result := service_tester.New(
		o.t,
		service_tester.WithDirectory(directory),
		service_tester.WithInventory(service_tester.Inventory(directory)),
	)
	result.Workspace.UseIndex(service_tester.IndexDirectory())
	files := system_tester.New(o.t)
	files.Write(
		result.Directory,
		"pkg/face/runner.go",
		"package face\n\ntype Runner interface {\n\tControl\n\tRun()\n\tSkip()\n}\n",
	)
	files.Write(
		result.Directory,
		"pkg/face/control.go",
		"package face\n\ntype Control interface {\n\tStop()\n}\n",
	)
	files.Write(
		result.Directory,
		"pkg/job/job.go",
		"package job\n\ntype Job struct{}\n\nfunc (j *Job) Run() {}\n\nfunc (j *Job) Skip() {}\n\nfunc (j *Job) Stop() {}\n\nfunc (j *Job) idle() {}\n",
	)
	files.Write(
		result.Directory,
		"pkg/start/start.go",
		"package start\n\nimport (\n\t\"example/pkg/face\"\n\t\"example/pkg/job\"\n)\n\nfunc Start(r face.Runner) {\n\tr.Run()\n\tr.Run()\n\tr.Stop()\n}\n\nfunc Direct(j *job.Job) {\n\tj.Run()\n}\n",
	)
	files.Write(
		result.Directory,
		"pkg/start/start_test.go",
		"package start\n\nimport (\n\t\"example/pkg/job\"\n\t\"testing\"\n)\n\nfunc TestDirect(t *testing.T) {\n\tnew(job.Job).Run()\n}\n",
	)
	files.Write(
		result.Directory,
		"pkg/kill/kill.go",
		"package kill\n\nimport \"os/exec\"\n\nfunc Kill(c *exec.Cmd) {\n\tc.Process.Kill()\n}\n",
	)

	return result
}
