package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"slices"
)

func (w *Walk) configures(variable string) bool {
	if slices.Contains(constant.DangerousVariables, variable) {
		return false
	}

	return slices.Contains(constant.ConfigurationVariables, variable) ||
		slices.Contains(w.configuration, variable)
}
