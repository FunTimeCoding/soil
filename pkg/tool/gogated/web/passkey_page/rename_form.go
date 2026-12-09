package passkey_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func renameForm(p *passkey.Passkey) gomponents.Node {
	return html.Form(
		html.Method("post"),
		html.Action(
			join.Empty(
				constant.PasskeysPrefix,
				p.Identifier,
				constant.RenameSuffix,
			),
		),
		html.FieldSet(
			html.Role("group"),
			html.Input(
				html.Type("text"),
				html.Name(constant.PasskeyNameField),
				html.Value(p.Name),
				gomponents.Attr("required", ""),
			),
			html.Button(
				html.Type("submit"),
				html.Class("secondary"),
				gomponents.Text("Rename"),
			),
		),
	)
}
