package system

import "path/filepath"

func AncestorPath(
	path string,
	levels int,
) string {
	result := path

	for range levels {
		result = filepath.Dir(result)
	}

	return result
}
