package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	"testing"
)

func TestPutSystemLeavesArgumentsUntouched(t *testing.T) {
	s := security_tester.New(t).Store()
	v := system.New("sierra", "trixie", 0)
	packages := []installed_package.Package{
		*installed_package.New("bash", "5.2", "bash", "5.2", ""),
	}
	assert.NoError(t, s.PutSystem(t.Context(), v, packages))
	assert.Integer(t, 0, int(v.Identifier))
	assert.True(t, v.CreateTime.IsZero())
	assert.Integer(t, 0, int(packages[0].Identifier))
	assert.Integer(t, 0, int(packages[0].SystemIdentifier))
}
