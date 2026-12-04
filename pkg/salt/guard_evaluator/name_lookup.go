package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) nameLookup(n string) *value.Value {
	if v, found := e.variables[n]; found {
		return v
	}

	switch kind, found := constant.ContextNames[n]; {
	case found && kind == constant.BuiltinGrains:
		return e.grains
	case found && kind == constant.BuiltinPillar:
		return e.pillar
	}

	return value.NewKind(constant.ValueKindUnknown)
}
