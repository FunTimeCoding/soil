package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"testing"
)

func TestUnclassifiedErrorAnswersReported500(t *testing.T) {
	a := classify.Answer(errors.New("disk full"))
	assert.Integer(t, 500, a.Status)
	assert.True(t, a.Captured)
}

func TestClassifiedErrorAnswersByItsClass(t *testing.T) {
	a := classify.Answer(not_found.Format("post not found: 8"))
	assert.Integer(t, 404, a.Status)
	assert.False(t, a.Captured)
}
