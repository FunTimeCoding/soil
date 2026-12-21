package playbook_text

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func word(o *ansible_event.Outcome) string {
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
