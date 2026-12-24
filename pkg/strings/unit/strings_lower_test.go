package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestLower(t *testing.T) {
	assert.Strings(
		t,
		[]string{"alfa", "bravo"},
		strings.Lower([]string{constant.UpperAlfa, constant.UpperBravo}),
	)
}
