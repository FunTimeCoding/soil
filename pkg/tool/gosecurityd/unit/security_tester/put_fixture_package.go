package security_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
)

func (o *Tester) PutFixturePackage(
	name string,
	release string,
	sourceVersion string,
	candidate string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.System().Put(
			o.t.Context(),
			system.New(name, release, 0),
			[]installed_package.Package{
				*installed_package.New(
					"libtango5",
					sourceVersion,
					"tango-utils",
					sourceVersion,
					candidate,
				),
			},
		),
	)
}
