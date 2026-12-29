package concern_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func remainder(
	count int,
	page string,
) gomponents.Node {
	text := gomponents.Text(fmt.Sprintf(constant.ConcernMoreFormat, count))

	if page == "" {
		return text
	}

	return html.A(html.Href(page), html.Target("_blank"), text)
}
