package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"testing"
)

func TestSystemEncloses(t *testing.T) {
	assert.True(t, system.Encloses("/src/user", "/src/user/pkg/a.go"))
	assert.True(t, system.Encloses("/src/user/", "/src/user/a.go"))
	assert.False(t, system.Encloses("/src/user", "/src/library/a.go"))
	assert.False(t, system.Encloses("/src/user", "/src/user-other/a.go"))
	assert.False(t, system.Encloses("/src/user", "relative/a.go"))
}
