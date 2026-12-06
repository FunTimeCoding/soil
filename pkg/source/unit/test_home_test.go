package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func TestTestHomeNames(t *testing.T) {
	assert.True(t, source.IsTestHome(systemConstant.UnitPath))
	assert.True(t, source.IsTestHome(systemConstant.IntegrationPath))
}

func TestTestHomeNearMissesKept(t *testing.T) {
	assert.Boolean(t, false, source.IsTestHome("unit_test"))
	assert.Boolean(t, false, source.IsTestHome("testdata"))
	assert.Boolean(t, false, source.IsTestHome("units"))
}
