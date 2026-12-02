package analysis

import "github.com/funtimecoding/soil/pkg/salt/types/dangling"

type Analysis struct {
	Reached          []string
	Possible         []string
	Unreached        []string
	Missing          []string
	UnreachedFiles   []string
	DeadEnvironments []string
	DanglingStates   []*dangling.Dangling
	DanglingFiles    []*dangling.Dangling
}
