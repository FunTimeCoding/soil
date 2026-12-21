package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"path/filepath"
)

func Glob(p string) []string {
	result, e := filepath.Glob(p)
	errors.Panic(e)

	return result
}
