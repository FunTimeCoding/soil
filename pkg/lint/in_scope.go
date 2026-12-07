package lint

import "github.com/funtimecoding/soil/pkg/lint/option"

func InScope(
	o *option.Lint,
	path string,
) bool {
	return len(o.Scopes) == 0 || WithinScopes(path, o.Scopes)
}
