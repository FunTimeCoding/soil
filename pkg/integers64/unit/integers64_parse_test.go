package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/integers64"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestMustParse(t *testing.T) {
	assert.Integer(t, 1, integers64.MustParse(stringsConstant.One))
	assert.Integer(t, 1, integers64.MustParse(" 1"))
}

func TestMustParseAll(t *testing.T) {
	assert.Any(t, []int64{}, integers64.MustParseAll([]string{}))
	assert.Any(t, []int64{5}, integers64.MustParseAll([]string{"5"}))
	assert.Any(t, []int64{1, 2}, integers64.MustParseAll([]string{"1", "2"}))
}
