package pruned_tree

import "io/fs"

func New(
	base fs.FS,
	prune func(string) bool,
) *Tree {
	return &Tree{base: base, prune: prune}
}
