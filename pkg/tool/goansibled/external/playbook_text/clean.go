package playbook_text

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"slices"
	"strings"
)

func clean(o *ansible_event.Outcome) map[string]any {
	debug := slices.Contains(constant.ViewDebugAction, o.Action)
	_, message := o.Fields[constant.ViewMessage]
	result := map[string]any{}

	for k, v := range o.Fields {
		if strings.HasPrefix(k, constant.ViewInternal) ||
			slices.Contains(constant.ViewDropped, k) {
			continue
		}

		if debug && message && !slices.Contains(constant.ViewDebugKept, k) {
			continue
		}

		result[k] = v
	}

	return result
}
