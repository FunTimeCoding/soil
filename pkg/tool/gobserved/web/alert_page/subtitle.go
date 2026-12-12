package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"slices"
	"strings"
)

func subtitle(a *alert.Alert) string {
	var parts []string

	for _, k := range constant.IdentifyingLabels {
		if v := a.Labels[k]; v != "" && !slices.Contains(parts, v) {
			parts = append(parts, v)
		}
	}

	return strings.Join(parts, stringsConstant.SpacedMiddot)
}
