package warm_tree

func (t *Tree) IsFile(p string) bool {
	e, found := t.Entry(p)

	return found && !e.Directory
}
