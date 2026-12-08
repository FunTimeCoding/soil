package module_graph

import "path/filepath"

func rootedTags(
	root string,
	files map[string][]string,
) map[string][]string {
	result := make(map[string][]string, len(files))

	for p, tags := range files {
		result[filepath.Join(root, filepath.FromSlash(p))] = tags
	}

	return result
}
