package gofix

import "github.com/funtimecoding/soil/pkg/lint"

func inScopes(
	root string,
	scopes []string,
	path string,
) bool {
	return lint.WithinScopes(rootRelative(root, path), scopes)
}
