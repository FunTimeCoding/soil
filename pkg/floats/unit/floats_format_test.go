package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/floats"
	"testing"
)

func TestFormat(t *testing.T) {
	assert.String(t, "0", floats.Format(0))
	assert.String(t, "0.1", floats.Format(0.1))
	assert.String(t, "1", floats.Format(1))
	assert.String(t, "1.1", floats.Format(1.1))
	assert.String(t, "1.12", floats.Format(1.12))
}

func TestFormatRounded(t *testing.T) {
	assert.String(t, "0.1", floats.FormatRounded(0.11))
	assert.String(t, "0.2", floats.FormatRounded(0.19))
}
