package passkey_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Table(passkeys []*passkey.Passkey) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(passkeys))

	for _, p := range passkeys {
		rows = append(
			rows,
			html.Tr(
				html.Td(renameForm(p)),
				html.Td(
					gomponents.If(
						p.BackupState,
						badge.New("synced").Quiet().Node(),
					),
					gomponents.If(
						p.CloneWarning,
						badge.New("refused: possible copy").Node(),
					),
				),
				layout.TimeCell(p.CreateTime),
				layout.TimeCell(p.LastUseTime),
				html.Td(
					action.New(
						join.Empty(
							constant.PasskeysPrefix,
							p.Identifier,
							constant.DeleteSuffix,
						),
						"Delete",
					).
						ButtonClass("secondary").
						Confirm(
							"Delete this passkey? It can no longer sign in.",
						).
						Small().
						Node(),
				),
			),
		)
	}

	return table.New("Name", "", "Added", "Last Used", "").
		Rows(rows).
		Empty("No passkeys yet.").
		Node()
}
