package run_view

import "github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"

func label(o *run_event.Outcome) string {
	if s, okay := o.ItemLabel.(string); okay {
		return s
	}

	return dump(o.ItemLabel)
}
