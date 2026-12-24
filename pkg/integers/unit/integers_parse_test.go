package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/integers"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestMustParse(t *testing.T) {
	assert.Integer(t, 1, integers.MustParse(stringsConstant.One))
	assert.Integer(t, 1, integers.MustParse(" 1"))
}

func TestMustParseAll(t *testing.T) {
	assert.Any(t, []int{}, integers.MustParseAll([]string{}))
	assert.Any(t, []int{5}, integers.MustParseAll([]string{"5"}))
	assert.Any(t, []int{1, 2}, integers.MustParseAll([]string{"1", "2"}))
}

func TestParseFallback(t *testing.T) {
	assert.Integer(t, 5, integers.ParseFallback(stringsConstant.Five, 0))
	assert.Integer(t, 5, integers.ParseFallback(" 5", 0))
}
