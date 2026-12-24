package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"io/fs"
)

func readPresent(
	base string,
	name string,
) ([]byte, bool, error) {
	r := system.Root(base)
	defer errors.LogClose(r)
	result, e := r.ReadFile(name)

	if errors.Is(e, fs.ErrNotExist) {
		return nil, false, nil
	}

	if e != nil {
		return nil, false, e
	}

	return result, true, nil
}
