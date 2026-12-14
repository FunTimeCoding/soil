package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/module_cache"
	"testing"
)

func TestModuleDirectoryFromEnvironment(t *testing.T) {
	t.Setenv(constant.ModuleCacheEnvironment, "/srv/module")
	assert.String(t, "/srv/module", module_cache.Directory())
}

func TestModuleDirectoryUnderFirstPath(t *testing.T) {
	t.Setenv(constant.ModuleCacheEnvironment, "")
	t.Setenv(constant.PathEnvironment, "/srv/alfa:/srv/bravo")
	assert.String(t, "/srv/alfa/pkg/mod", module_cache.Directory())
}
