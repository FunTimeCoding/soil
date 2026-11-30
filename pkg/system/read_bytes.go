package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func ReadBytes(
	base string,
	name string,
) ([]byte, error) {
	r, e := os.OpenRoot(base)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(r)

	return r.ReadFile(name)
}
