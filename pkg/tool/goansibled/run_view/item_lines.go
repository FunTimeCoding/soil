package run_view

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
)

func itemLines(
	host string,
	o *run_event.Outcome,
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
