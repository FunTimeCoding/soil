package whitelist_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	"maragu.dev/gomponents"
	"net/url"
)

func KeepForm(
	values url.Values,
	alert string,
) gomponents.Node {
	return entry.New(constant.KeepPath, "Keep").
		Identifier(constant.KeepForm).
		Heading("Keep a domain's cookies").
		Alert(alert).
		Text(constant.DomainField, "Domain", values.Get(constant.DomainField)).
		Required().
		Node()
}
