package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func TestDirectoryTail(t *testing.T) {
	assert.String(
		t,
		"/test",
		system.DirectoryTail("/some/long/path/test", constant.FixtureDirectory),
	)
}
