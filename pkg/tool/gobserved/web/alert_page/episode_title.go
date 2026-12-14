package alert_page

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"strings"
)

func episodeTitle(e *alert_history.Episode) string {
	return strings.Join(
		[]string{
			subtitle(e.Labels),
			time.FormatCompact(e.Start),
			episodeLength(e.End.Sub(e.Start)),
		},
		stringsConstant.SpacedMiddot,
	)
}
