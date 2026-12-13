package alert_page

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"slices"
	"strings"
)

func subtitle(labels map[string]string) string {
	var parts []string

	for _, k := range constant.IdentifyingLabels {
		if v := labels[k]; v != "" && !slices.Contains(parts, v) {
			parts = append(parts, v)
		}
	}

	return strings.Join(parts, stringsConstant.SpacedMiddot)
}
