package reach

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source"
	"io/fs"
	"path/filepath"
	"strings"
)

func hasGoBeneath(directory string) bool {
	found := false
	e := filepath.WalkDir(
		directory,
		func(path string, entry fs.DirEntry, f error) error {
			if f != nil {
				return nil
			}

			if entry.IsDir() {
				if path != directory && source.IsExcludedDirectory(entry.Name()) {
					return filepath.SkipDir
				}

				return nil
			}

			if strings.HasSuffix(entry.Name(), soil.GoExtension) {
				found = true

				return filepath.SkipAll
			}

			return nil
		},
	)
	errors.PanicOnError(e)

	return found
}
