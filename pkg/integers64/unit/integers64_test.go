package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/integers64"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"testing"
)

func TestMustInteger32(t *testing.T) {
	assert.Integer(t, 0, integers64.MustInteger32(0))
}

func TestFormat(t *testing.T) {
	assert.String(t, "1", integers64.Format(1))
}

func TestMillisecondTime(t *testing.T) {
	assert.String(
		t,
		"1970-01-01 00:00",
		integers64.MillisecondTime(0).Format(timeConstant.DateMinute),
	)
}

func TestMustUnsignedInteger32(t *testing.T) {
	assert.Integer(t, 0, integers64.MustUnsignedInteger32(0))
}
