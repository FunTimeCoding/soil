package system

import "path/filepath"

func PathUp(
	path string,
	levels int,
) string {
	result := path

	for range levels {
		result = filepath.Dir(result)
	}

	return result
}
