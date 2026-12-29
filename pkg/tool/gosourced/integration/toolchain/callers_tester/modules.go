package callers_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
)

func (o *Tester) Modules(released bool) *service_tester.Tester {
	o.t.Helper()
	library := o.library("")
	built := library
	call := "j.Run()"

	if released {
		built = o.library("\nfunc (j *Job) Gone() {}\n")
		call = "j.Run()\n\tj.Gone()"
	}

	user := o.t.TempDir()
	files := system_tester.New(o.t)
	files.Write(
		user,
		"go.mod",
		fmt.Sprintf(
			"module example\n\ngo 1.26.3\n\nrequire other.test/lib v0.0.0\n\nreplace other.test/lib => %s\n",
			built,
		),
	)
	files.Write(
		user,
		"pkg/caller/call.go",
		fmt.Sprintf(
			"package caller\n\nimport \"other.test/lib/pkg/job\"\n\nfunc Call(j *job.Job) {\n\t%s\n}\n",
			call,
		),
	)
	files.Write(
		user,
		"pkg/mine/mine.go",
		"package mine\n\ntype Mine struct{}\n\nfunc (m *Mine) Own() {}\n\nfunc Use(m *Mine) {\n\tm.Own()\n}\n",
	)
	i := inventory.New()
	i.Add("lib", library)
	i.Add("user", user)
	result := service_tester.New(
		o.t,
		service_tester.WithDirectory(user),
		service_tester.WithInventory(i),
	)
	result.Workspace.UseIndex(service_tester.IndexDirectory())

	return result
}
