package server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func passkeyForm() []gomponents.Node {
	return []gomponents.Node{
		html.Form(
			html.ID(constant.PasskeyFormIdentifier),
			html.Method("post"),
			html.Action(constant.PasskeyFinishPath),
			hiddenInput(constant.PasskeyCredentialField, ""),
			html.P(
				html.ID(constant.PasskeyFailureIdentifier),
				html.Hidden("true"),
				html.Style("color: var(--pico-del-color);"),
			),
		),
		html.Script(
			gomponents.Raw(
				fmt.Sprintf(
					constant.PasskeyScript,
					constant.PasskeyFormIdentifier,
					constant.PasskeyFailureIdentifier,
					constant.PasskeyBeginPath,
					constant.PasskeyCredentialField,
					constant.MediationParameter,
					constant.PasskeyButtonIdentifier,
				),
			),
		),
	}
}
