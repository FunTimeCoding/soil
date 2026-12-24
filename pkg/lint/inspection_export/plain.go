package inspection_export

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"html"
	"strings"
)

func plain(description string) string {
	return strings.TrimSpace(
		strings.TrimSuffix(
			constant.InspectionMarkup.ReplaceAllString(
				html.UnescapeString(description),
				"",
			),
			constant.InspectionLocation,
		),
	)
}
