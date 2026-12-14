package alert_page

import (
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"strings"
)

func levelBadge(level string) gomponents.Node {
	if level == "" {
		return nil
	}

	b := badge.New(strings.ToLower(level))

	switch strings.ToLower(level) {
	case "error":
		b.Color(webConstant.BadColor)
	case "warn", "warning":
		b.Color(webConstant.WarnColor)
	default:
		b.Quiet()
	}

	return b.Node()
}
