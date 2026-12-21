package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"testing"
)

func TestMarkResponse(t *testing.T) {
	_, e := response.Fail("")
	assert.NoError(t, e)
	_, f := response.Success("")
	assert.NoError(t, f)
	_, g := response.FailAny("")
	assert.NoError(t, g)
	_, h := response.SuccessAny("")
	assert.NoError(t, h)
}
