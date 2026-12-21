package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func ReadLink(name string) string {
	result, e := os.Readlink(name)
	errors.Panic(e)

	return result
}
