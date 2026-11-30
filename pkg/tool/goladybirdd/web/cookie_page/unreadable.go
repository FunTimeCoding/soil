package cookie_page

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Unreadable() gomponents.Node {
	return html.P(
		html.Class(webConstant.AbsentClass),
		gomponents.Text(
			"The profile's cookies could not be read - the failure is reported.",
		),
	)
}
