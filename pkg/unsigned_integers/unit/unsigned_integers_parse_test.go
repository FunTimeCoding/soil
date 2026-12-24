package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/unsigned_integers"
	"testing"
)

func TestMustParse(t *testing.T) {
	assert.Integer(t, 1, unsigned_integers.MustParse(stringsConstant.One))
	assert.Integer(t, 1, unsigned_integers.MustParse(" 1"))
}

func TestParseFallback(t *testing.T) {
	assert.Integer(
		t,
		5,
		unsigned_integers.ParseFallback(stringsConstant.Five, 0),
	)
	assert.Integer(t, 5, unsigned_integers.ParseFallback(" 5", 0))
}
