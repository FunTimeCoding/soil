package history_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"strings"
)

func RecordLines(records []client.HistoryRecord) string {
	var result []string

	for _, r := range records {
		end := ""

		if r.End != nil {
			end = *r.End
		}

		result = append(
			result,
			fmt.Sprintf(
				"%d %s %s %s %s %s",
				r.Identifier,
				r.Instance,
				r.Name,
				r.Status,
				r.Start,
				end,
			),
		)
	}

	return strings.Join(result, "\n")
}
