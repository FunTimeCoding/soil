package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/go_cache"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"path/filepath"
	"testing"
)

func TestDirectoryFromEnvironment(t *testing.T) {
	t.Setenv(constant.CacheEnvironment, "/srv/cache")
	assert.String(t, "/srv/cache", go_cache.Directory())
}

func TestDirectoryDefaultUnderUserCache(t *testing.T) {
	t.Setenv(constant.CacheEnvironment, "")
	assert.String(t, "go-build", filepath.Base(go_cache.Directory()))
}
