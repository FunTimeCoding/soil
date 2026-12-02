package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"path"
	"strings"
)

func (t *Tree) homeOwner(file string) string {
	for d := path.Dir(file); d != "."; d = path.Dir(d) {
		name := strings.ReplaceAll(d, "/", constant.StateSeparator)

		if _, exists := t.states[name]; exists {
			return name
		}
	}

	return ""
}
