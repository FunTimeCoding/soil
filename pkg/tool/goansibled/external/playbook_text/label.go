package playbook_text

import "github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"

func label(o *ansible_event.Outcome) string {
	if s, okay := o.ItemLabel.(string); okay {
		return s
	}

	return dump(o.ItemLabel)
}
