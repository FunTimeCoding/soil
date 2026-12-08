package example

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func Lookup(
	t *testing.T,
	things map[string]*Thing,
) string {
	found := things["alfa"]
	assert.NotNil(t, found)

	return found.Name
}
