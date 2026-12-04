package guard_evaluator

import "github.com/funtimecoding/soil/pkg/salt/types/value"

type Evaluator struct {
	grains    *value.Value
	pillar    *value.Value
	variables map[string]*value.Value
}
