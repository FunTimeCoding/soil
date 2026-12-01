package run_view

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
	"slices"
	"strings"
)

func clean(o *run_event.Outcome) map[string]any {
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
