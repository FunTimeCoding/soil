package module_graph

import "path/filepath"

func excludedAbove(
	root string,
	path string,
) bool {
	for directory := filepath.Dir(path); directory != root &&
		len(directory) > len(root); directory = filepath.Dir(directory) {
		if Excluded(root, directory) {
			return true
		}
	}

	return false
}
