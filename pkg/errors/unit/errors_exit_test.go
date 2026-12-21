package unit

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"testing"
)

func TestExit(t *testing.T) {
	errors.Exit(nil)
}
