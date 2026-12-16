package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"testing"
)

func TestCoerce(t *testing.T) {
	assert.Any(t, nil, soilErrors.Coerce(nil))
	assert.Any(t, nil, soilErrors.Coerce(""))
	assert.Any(t, errors.New("a"), soilErrors.Coerce(errors.New("a")))
	assert.Any(t, errors.New("non-error: a"), soilErrors.Coerce("a"))
}
