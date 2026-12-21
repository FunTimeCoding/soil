package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func DeleteFile(name string) {
	errors.Panic(os.Remove(name))
}
