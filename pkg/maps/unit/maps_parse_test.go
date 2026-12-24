package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/maps"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestParse(t *testing.T) {
	assert.Any(
		t,
		map[string]string{"A": "a", "B": "b"},
		maps.Parse([]string{"A=a", "B=b"}, stringsConstant.Equals),
	)
}
