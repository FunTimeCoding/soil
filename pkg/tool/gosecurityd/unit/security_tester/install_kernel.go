package security_tester

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
)

func (o *Tester) InstallKernel(
	name string,
	running string,
	versions ...string,
) {
	o.t.Helper()
	packages := make([]installed_package.Package, 0, len(versions))

	for _, v := range versions {
		packages = append(
			packages,
			*installed_package.New(
				join.Empty(constant.KernelImagePrefix, v, "-amd64"),
				join.Empty(v, "-1"),
				"linux-signed-amd64",
				join.Empty(v, "+1"),
				"",
			),
		)
	}

	o.putKernel(name, "trixie", join.Empty(running, "-amd64"), packages...)
}
