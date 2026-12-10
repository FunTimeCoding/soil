package policy

import "maps"

func (w *Walk) scoped(f func() bool) bool {
	base := w.base
	variables := maps.Clone(w.variables)
	functions := maps.Clone(w.functions)
	result := f()
	w.base = base
	w.variables = variables
	w.functions = functions

	return result
}
