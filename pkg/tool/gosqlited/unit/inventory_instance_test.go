package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"testing"
)

func TestInstanceWithRelativePathRefused(t *testing.T) {
	assert.True(
		t,
		validation.Is(sqlite_instance.New("alfa", "alfa.sqlite").Validate()),
	)
}

func TestInstanceWithAbsolutePathValid(t *testing.T) {
	assert.NoError(
		t,
		sqlite_instance.New("alfa", "/var/alfa.sqlite").Validate(),
	)
}
