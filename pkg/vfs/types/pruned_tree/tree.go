package pruned_tree

import "io/fs"

type Tree struct {
	base  fs.FS
	prune func(string) bool
}
