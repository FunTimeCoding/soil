package unit

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"testing"
)

func TestPanic(t *testing.T) {
	errors.Panic(nil)
}
