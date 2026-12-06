package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"testing"
)

func TestExcludedDirectoryGoToolNames(t *testing.T) {
	assert.True(t, source.IsExcludedDirectory("testdata"))
	assert.True(t, source.IsExcludedDirectory("vendor"))
	assert.True(t, source.IsExcludedDirectory("_session"))
	assert.True(t, source.IsExcludedDirectory(".git"))
}

func TestExcludedDirectoryOrdinaryNamesKept(t *testing.T) {
	assert.Boolean(t, false, source.IsExcludedDirectory(soil.CurrentDirectory))
	assert.Boolean(t, false, source.IsExcludedDirectory("pkg"))
	assert.Boolean(t, false, source.IsExcludedDirectory("vendored"))
}
