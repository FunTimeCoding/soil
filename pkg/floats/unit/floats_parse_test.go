package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/floats"
	"testing"
)

func TestMustParse(t *testing.T) {
	assert.Float(t, 1, floats.MustParse("1.0"))
	assert.Float(t, 1, floats.MustParse(" 1.0"))
}

func TestParseFallback(t *testing.T) {
	assert.Float(t, 0.5, floats.ParseFallback("0.5", 0))
	assert.Float(t, 0.5, floats.ParseFallback(" 0.5", 0))
}
