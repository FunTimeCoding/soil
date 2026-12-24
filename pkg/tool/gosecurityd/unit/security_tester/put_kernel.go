package security_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
)

func (o *Tester) putKernel(
	name string,
	release string,
	kernel string,
	packages ...installed_package.Package,
) {
	o.t.Helper()
	v := system.New(name, release, 0)
	v.Kernel = kernel
	assert.NoError(o.t, o.System().Put(o.t.Context(), v, packages))
}
