package file

import "cmp"

func ComparePath(
	a *File,
	b *File,
) int {
	return cmp.Compare(a.Path, b.Path)
}
