package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	"testing"
)

func TestCancelledPutKeepsStoredPackages(t *testing.T) {
	o := security_tester.New(t)
	assert.NoError(
		t,
		o.System().Put(
			t.Context(),
			system.New("victor", "trixie", 0),
			[]installed_package.Package{
				*installed_package.New("romeo", "1.0-1", "romeo", "1.0-1", ""),
			},
		),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	e := o.System().Put(
		x,
		system.New("victor", "trixie", 0),
		[]installed_package.Package{
			*installed_package.New("sierra", "1.0-1", "sierra", "1.0-1", ""),
		},
	)
	v, f := o.Store().System(t.Context(), "victor")
	assert.NoError(t, f)
	packages, g := o.Store().Packages(t.Context(), v.Identifier)
	assert.NoError(t, g)
	assert.Count(t, 1, packages)
	assert.String(t, "romeo", packages[0].Name)
	assert.ErrorIs(t, e, context.Canceled)
}
