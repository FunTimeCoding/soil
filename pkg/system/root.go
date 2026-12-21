package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func Root(name string) *os.Root {
	result, e := os.OpenRoot(name)
	errors.Panic(e)

	return result
}
