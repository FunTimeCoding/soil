package workspace

import "github.com/funtimecoding/soil/pkg/source/build_tag"

func (w *Workspace) Tags(directory string) []string {
	if tags, found := w.tags[directory]; found {
		return tags
	}

	result := build_tag.Discover(w.layer.Trees().Tree(directory))
	w.tags[directory] = result

	return result
}
