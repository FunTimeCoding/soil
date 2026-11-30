package fetch

import (
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"strings"
)

func List(plugin string) []string {
	var result []string

	for _, c := range monitorConstant.Collectors {
		result = append(result, c.Name)
	}

	if plugin != "" {
		if strings.HasPrefix(plugin, stringsConstant.Plus) {
			result = append(result, split.Comma(plugin)...)
		} else {
			result = split.Comma(plugin)
		}
	}

	return result
}
