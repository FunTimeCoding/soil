package repository

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"path"
	"path/filepath"
	"strings"
)

func (r *Repository) siblingTests(sibling string) []string {
	t := r.trees.Tree(r.Absolute(sibling))
	ignored := r.siblingIgnored[sibling]
	var result []string
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			return !strings.HasPrefix(path.Base(relative), soil.CurrentDirectory) &&
				(ignored == nil || !ignored(relative))
		},
		func(
			relative string,
			_ *tree_entry.Entry,
		) {
			if strings.HasSuffix(relative, soil.TestSuffix) {
				result = append(
					result,
					filepath.Join(t.Root(), filepath.FromSlash(relative)),
				)
			}
		},
	)

	return result
}
