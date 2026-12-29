package raid_page

import (
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_report"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"maragu.dev/gomponents"
)

func reportButton(
	r *raid.Raid,
	v *raid_report.Report,
	path string,
) gomponents.Node {
	if !v.Available || r.Running {
		return gomponents.Group(nil)
	}

	if v.File != "" {
		return action.New(path, "Generate again").
			ButtonClass("secondary outline").
			Small().
			Node()
	}

	return action.New(path, "Generate report").Node()
}
