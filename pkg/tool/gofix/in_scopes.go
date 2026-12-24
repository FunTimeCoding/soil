package gofix

import "github.com/funtimecoding/soil/pkg/lint"

func inScopes(
	root string,
	scopes []string,
	path string,
) bool {
	return lint.Covers(scopes, rootRelative(root, path))
}
