package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func Remove(path string) {
	errors.Panic(os.RemoveAll(path))
}
