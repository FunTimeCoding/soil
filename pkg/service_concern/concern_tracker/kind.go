package concern_tracker

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker/concern_kind"
)

func (t *Tracker) kind(name string) *concern_kind.Kind {
	for _, k := range t.kinds {
		if k.Name == name {
			return k
		}
	}

	panic(fmt.Sprintf("untracked concern kind: %s", name))
}
