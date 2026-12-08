package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"testing"
)

func TestMarkResponse(t *testing.T) {
	_, e := response.Fail("")
	assert.FatalOnError(t, e)
	_, f := response.Success("")
	assert.FatalOnError(t, f)
	_, g := response.FailAny("")
	assert.FatalOnError(t, g)
	_, h := response.SuccessAny("")
	assert.FatalOnError(t, h)
}
