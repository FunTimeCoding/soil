package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func itemLines(
	host string,
	o *ansible_event.Outcome,
) []string {
	var result []string

	for _, item := range o.Results {
		result = append(
			result,
			verbose(
				item,
				fmt.Sprintf(constant.ViewItem, word(item), host, label(item)),
			),
		)
	}

	return result
}
