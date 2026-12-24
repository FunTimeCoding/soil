package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/list"
	"github.com/funtimecoding/soil/pkg/list/fixture"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestStrings(t *testing.T) {
	assert.Strings(
		t,
		[]string{"Alfa", "Bravo"},
		list.Strings(
			[]fixture.Text{
				stringsConstant.UpperAlfa,
				stringsConstant.UpperBravo,
			},
		),
	)
}
