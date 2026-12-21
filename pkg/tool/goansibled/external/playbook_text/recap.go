package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"maps"
	"slices"
	"strings"
)

func recap(stats map[string]*ansible_event.Stat) []string {
	var result []string

	for _, host := range slices.Sorted(maps.Keys(stats)) {
		s := stats[host]
		result = append(
			result,
			strings.TrimRight(
				fmt.Sprintf(
					constant.ViewRecapHost,
					host,
					join.Space(
						count(constant.ViewRecapOkay, s.Okay),
						count(constant.ViewRecapChanged, s.Changed),
						count(constant.ViewRecapUnreachable, s.Unreachable),
						count(constant.ViewRecapFailed, s.Failures),
						count(constant.ViewRecapSkipped, s.Skipped),
						count(constant.ViewRecapRescued, s.Rescued),
						count(constant.ViewRecapIgnored, s.Ignored),
					),
				),
				" ",
			),
		)
	}

	return result
}
