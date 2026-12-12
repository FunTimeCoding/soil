package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"testing"
)

func TestPaginateSlicePagesWithinBounds(t *testing.T) {
	assert.Strings(
		t,
		[]string{"bravo"},
		paginate.Slice([]string{"alfa", "bravo", "charlie"}, 1, 1),
	)
}

func TestPaginateSliceOverrunAnswersEmpty(t *testing.T) {
	v := paginate.Slice([]string{"alfa"}, 0, 1)
	assert.NotNil(t, v)
	assert.Count(t, 0, v)
}

func TestPaginateSliceEmptyStaysEmpty(t *testing.T) {
	assert.NotNil(t, paginate.Slice([]string{}, 0, 0))
}

func TestPaginateSliceNilStaysNil(t *testing.T) {
	assert.Nil(t, paginate.Slice[string](nil, 0, 0))
}
