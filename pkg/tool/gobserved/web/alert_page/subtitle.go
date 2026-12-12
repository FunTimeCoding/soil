package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"strings"
)

func subtitle(a *alert.Alert) string {
	var parts []string

	for _, k := range constant.IdentifyingLabels {
		if v := string(a.Labels[k]); v != "" {
			parts = append(parts, v)
		}
	}

	return strings.Join(parts, stringsConstant.SpacedMiddot)
}
