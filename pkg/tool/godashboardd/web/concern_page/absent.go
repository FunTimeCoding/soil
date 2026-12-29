package concern_page

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func absent(text string) gomponents.Node {
	return html.P(html.Class(webConstant.AbsentClass), gomponents.Text(text))
}
