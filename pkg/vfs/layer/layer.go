package layer

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

type Layer struct {
	parent       *Layer
	trees        *warm_forest.Forest
	roots        []string
	generation   uint64
	written      map[string][]byte
	removed      map[string]bool
	renamed      map[string]string
	original     map[string][]byte
	unread       map[string]bool
	expected     map[string][]byte
	moves        map[string]string
	directories  map[string]bool
	order        []string
	writes       int
	beforeCommit func()
}
