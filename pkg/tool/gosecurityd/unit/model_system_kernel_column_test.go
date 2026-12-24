package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"testing"
)

func TestStoredKernelVersionsReadThroughTheirColumn(t *testing.T) {
	d := lite.NewMemory()
	assert.NoError(t, d.Exec(constant.FixtureKernelSystemTable).Error)
	assert.NoError(t, d.Exec(constant.FixtureKernelSystemRow).Error)
	migrate.AutoMigrate(d.WithContext(t.Context()))
	var v []*system.System
	assert.NoError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.Count(t, 1, v[0].KernelVersions)
	assert.String(t, "6.12.0", v[0].KernelVersions[0].Version)
	assert.False(t, d.Migrator().HasColumn(system.Stub(), "kernel_versions"))
}
