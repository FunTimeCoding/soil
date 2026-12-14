package removal

import (
	"io/fs"
	"os"
	"path/filepath"
)

func unlock(path string) (int64, error) {
	var result int64
	e := filepath.WalkDir(
		path,
		func(
			p string,
			d fs.DirEntry,
			f error,
		) error {
			if f != nil {
				return f
			}

			if d.IsDir() {
				return os.Chmod(p, 0o755)
			}

			if i, g := d.Info(); g == nil {
				result += i.Size()
			}

			return nil
		},
	)

	return result, e
}
