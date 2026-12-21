package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os/exec"
)

func LookPath(name string) string {
	result, e := exec.LookPath(name)
	errors.Panic(e)

	return result
}
