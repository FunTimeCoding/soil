package entry_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"net/url"
)

func AddForm(
	values url.Values,
	alert string,
	signed bool,
) gomponents.Node {
	form := entry.New(constant.AddEntryPath, constant.AddEntryTitle).
		Identifier(constant.AddFormMark).
		Swap(join.Empty("#", constant.AddFormMark), webConstant.SwapOuter).
		Alert(alert).
		Text(constant.Action, "Action (required)", values.Get(constant.Action)).
		Required().
		Placeholder("e.g. restarted web server")

	if !signed {
		form = form.
			Text(constant.Actor, "Who (required)", values.Get(constant.Actor)).
			Required().
			Placeholder("e.g. jdoe")
	}

	return form.
		Text(constant.System, "System", values.Get(constant.System)).
		Placeholder("e.g. worker1").
		Text(constant.Service, "Service", values.Get(constant.Service)).
		Placeholder("e.g. nginx").
		TextArea(
			constant.Description,
			"Description",
			values.Get(constant.Description),
		).
		Placeholder("Optional details...").
		Lines("3").
		Node()
}
