package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/text/single_line"
	"testing"
)

func TestSingleLineJoinsWithSeparator(t *testing.T) {
	assert.String(
		t,
		"a b",
		single_line.New(stringsConstant.Space).Add("a").Add("b").Render(),
	)
}

func TestSingleLineSkipsEmpty(t *testing.T) {
	assert.String(
		t,
		"a",
		single_line.New(stringsConstant.Space).Add("").Add("a").Render(),
	)
}
