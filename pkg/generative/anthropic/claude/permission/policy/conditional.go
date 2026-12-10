package policy

import "maps"

func (w *Walk) conditional(f func() bool) bool {
	base := w.base
	variables := maps.Clone(w.variables)
	functions := maps.Clone(w.functions)
	result := f()

	if w.base != base {
		w.base = ""
	}

	for name, value := range w.variables {
		if before, okay := variables[name]; !okay || before != value {
			delete(w.variables, name)
		}
	}

	for name, body := range w.functions {
		if before, okay := functions[name]; !okay || before != body {
			delete(w.functions, name)
		}
	}

	return result
}
