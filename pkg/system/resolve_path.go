package system

import "path/filepath"

func ResolvePath(
	directory string,
	path string,
) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(directory, path)
}
