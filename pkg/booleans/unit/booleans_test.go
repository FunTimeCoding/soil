package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/booleans"
	"testing"
)

func TestFormat(t *testing.T) {
	assert.String(t, "1", booleans.Format(true))
	assert.String(t, "0", booleans.Format(false))
}
