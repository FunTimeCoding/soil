package alert_page

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"maps"
	"slices"
	"strings"
)

func Subtitle(labels map[string]string) string {
	parts := labelValues(labels, constant.IdentifyingLabels)

	if len(parts) == 0 {
		var own []string

		for _, k := range slices.Sorted(maps.Keys(labels)) {
			if !slices.Contains(constant.ParsedLabels, k) {
				own = append(own, k)
			}
		}

		parts = labelValues(labels, own)
	}

	return strings.Join(parts, stringsConstant.SpacedMiddot)
}
