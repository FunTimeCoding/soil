package build_tag

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
)

func header(
	system fs.FS,
	name string,
) []string {
	file, e := system.Open(name)

	if e != nil {
		return nil
	}

	defer errors.LogClose(file)

	return extractFrom(file)
}
