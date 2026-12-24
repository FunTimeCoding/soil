package system

import (
	"os"
	"path/filepath"
)

func MarkerDirectory(
	directory string,
	marker string,
) string {
	for {
		if _, e := os.Stat(filepath.Join(directory, marker)); e == nil {
			return directory
		}

		parent := filepath.Dir(directory)

		if parent == directory {
			return ""
		}

		directory = parent
	}
}
