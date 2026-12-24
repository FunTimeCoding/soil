package module_cache

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"golang.org/x/mod/module"
)

func key(
	path string,
	version string,
) (string, bool) {
	p, e := module.EscapePath(path)
	v, f := module.EscapeVersion(version)

	if e != nil || f != nil {
		return "", false
	}

	return join.Empty(p, stringsConstant.Arobase, v), true
}
