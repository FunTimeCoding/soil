package render_coverage

import (
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/minion_key"
)

func New() *Coverage {
	return &Coverage{
		Reach:    map[minion_key.Key]map[string]bool{},
		Rendered: map[string]int{},
		Firing:   map[*edge.Edge]bool{},
		Failing:  map[string][]string{},
	}
}
