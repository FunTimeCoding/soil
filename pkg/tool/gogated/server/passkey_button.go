package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func passkeyButton() gomponents.Node {
	return html.Button(
		html.ID(constant.PasskeyButtonIdentifier),
		html.Type("button"),
		html.Class("secondary"),
		gomponents.Text(constant.PasskeyButtonLabel),
	)
}
