package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func ExecutablePath() string {
	result, e := os.Executable()
	errors.Panic(e)

	return result
}
