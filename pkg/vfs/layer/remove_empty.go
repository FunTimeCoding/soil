package layer

import (
	"os"
	"path/filepath"
)

func removeEmpty(directory string) error {
	entries, e := os.ReadDir(directory)

	if os.IsNotExist(e) {
		return nil
	}

	if e != nil {
		return e
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		if f := removeEmpty(filepath.Join(directory, entry.Name())); f != nil {
			return f
		}
	}

	remaining, f := os.ReadDir(directory)

	if f != nil || len(remaining) > 0 {
		return f
	}

	return os.Remove(directory)
}
