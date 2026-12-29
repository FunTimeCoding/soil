package board_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"github.com/funtimecoding/soil/pkg/web/component/card"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func staleCard(
	e *request_entry.Entry,
	now time.Time,
) gomponents.Node {
	r := e.Request

	return card.New(r.Title).
		Identifier(
			fmt.Sprintf(
				constant.StaleCardFormat,
				e.Instance,
				r.Project,
				r.Identifier,
			),
		).
		Task().
		Accent(webConstant.WarnColor).
		Subtitle(e.Reference()).
		State(
			badge.Row(
				badge.New(
					fmt.Sprintf(
						constant.StaleAgeFormat,
						int(now.Sub(*r.Create).Hours())/24,
					),
				).
					Color(webConstant.WarnColor).
					Node(),
			),
		).
		Footer(
			html.A(
				html.Href(r.Link),
				html.Target("_blank"),
				gomponents.Text(constant.StaleLinkLabel),
			),
		).
		Node()
}
