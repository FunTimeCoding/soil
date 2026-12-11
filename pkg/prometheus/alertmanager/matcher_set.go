package alertmanager

import (
	"fmt"
	"github.com/prometheus/alertmanager/api/v2/models"
	"slices"
)

func matcherSet(v models.Matchers) []string {
	var result []string

	for _, m := range v {
		equal := m.IsEqual == nil || *m.IsEqual
		result = append(
			result,
			fmt.Sprintf("%s %t %t %s", *m.Name, *m.IsRegex, equal, *m.Value),
		)
	}

	slices.Sort(result)

	return result
}
