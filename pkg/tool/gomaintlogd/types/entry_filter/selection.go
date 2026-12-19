package entry_filter

import "github.com/funtimecoding/soil/pkg/time/window"

type Selection struct {
	System  *string
	Service *string
	Actor   *string
	Window  *window.Window
	Limit   *int
}
