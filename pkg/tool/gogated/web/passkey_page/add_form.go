package passkey_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func AddForm() []gomponents.Node {
	return []gomponents.Node{
		html.Form(
			html.ID(constant.PasskeyEnrolmentFormIdentifier),
			html.FieldSet(
				html.Role("group"),
				html.Input(
					html.Type("text"),
					html.Name(constant.PasskeyNameField),
					html.Placeholder("Name, such as laptop or phone"),
				),
				html.Button(
					html.Type("submit"),
					gomponents.Text(constant.PasskeyAddLabel),
				),
			),
			html.P(
				html.ID(constant.PasskeyEnrolmentFailureIdentifier),
				html.Hidden("true"),
				html.Style("color: var(--pico-del-color);"),
			),
		),
		html.Script(
			gomponents.Raw(
				fmt.Sprintf(
					constant.PasskeyEnrolmentScript,
					constant.PasskeyEnrolmentFormIdentifier,
					constant.PasskeyEnrolmentFailureIdentifier,
					constant.PasskeyEnrolmentBeginPath,
					constant.PasskeyEnrolmentFinishPath,
					constant.PasskeyNameField,
				),
			),
		),
	}
}
