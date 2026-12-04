package line

import "github.com/funtimecoding/soil/pkg/salt/types/guard"

type Line struct {
	Text   string
	Guards []*guard.Guard
	Number int
	Placed bool
}
