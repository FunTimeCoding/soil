package warm_tree

import "path"

func (t *Tree) Children(directory string) []string {
	_, children := t.state()

	return children[path.Clean(directory)]
}
