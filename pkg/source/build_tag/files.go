package build_tag

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source"
	"io/fs"
	"strings"
)

func Files(system fs.FS) map[string][]string {
	result := make(map[string][]string)
	errors.PanicOnError(
		fs.WalkDir(
			system,
			soil.CurrentDirectory,
			func(
				p string,
				d fs.DirEntry,
				e error,
			) error {
				if e != nil {
					return nil
				}

				if d.IsDir() {
					if source.IsExcludedDirectory(d.Name()) {
						return fs.SkipDir
					}

					return nil
				}

				if !strings.HasSuffix(p, soil.GoExtension) {
					return nil
				}

				if tags := header(system, p); len(tags) > 0 {
					result[p] = tags
				}

				return nil
			},
		),
	)

	return result
}
