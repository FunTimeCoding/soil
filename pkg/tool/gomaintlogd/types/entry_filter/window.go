package entry_filter

import "github.com/funtimecoding/soil/pkg/time/window"

func (f *Filter) window() *window.Window {
	if f.selection.Window == nil {
		f.selection.Window = window.Whole()
	}

	return f.selection.Window
}
