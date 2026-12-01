package run_view

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
)

func word(o *run_event.Outcome) string {
	switch {
	case o.Failed:
		return constant.ViewFailedItem
	case o.Skipped:
		return constant.ViewSkipping
	case o.Changed:
		return constant.ViewChanged
	}

	return constant.ViewOkay
}
