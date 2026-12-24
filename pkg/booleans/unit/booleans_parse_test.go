package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/booleans"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestParse(t *testing.T) {
	assert.True(t, booleans.Parse(stringsConstant.BooleanTrue))
	assert.False(t, booleans.Parse(stringsConstant.BooleanFalse))
}
