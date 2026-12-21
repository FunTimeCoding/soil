package client_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	"maragu.dev/gomponents"
	"net/url"
)

func CreateForm(
	values url.Values,
	alert string,
) gomponents.Node {
	scopes := values.Get(constant.ScopesField)

	if scopes == "" {
		scopes = join.Space(constant.FleetScopes...)
	}

	return entry.New(constant.CreatePath, "Create").
		Alert(alert).
		Text(
			constant.DaemonField,
			"Daemon name",
			values.Get(constant.DaemonField),
		).
		Required().
		TextArea(
			constant.LocatorsField,
			"Redirect Locators, to authenticate people (one per line)",
			values.Get(constant.LocatorsField),
		).
		Lines("3").
		Text(
			constant.AudiencesField,
			"Daemons it calls (space-separated)",
			values.Get(constant.AudiencesField),
		).
		Text(constant.ScopesField, "Scopes", scopes).
		Node()
}
