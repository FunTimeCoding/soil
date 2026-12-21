package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func MakeDirectory(path string) {
	errors.Panic(os.MkdirAll(path, 0755))
}
