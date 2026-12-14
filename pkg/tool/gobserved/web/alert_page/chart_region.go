package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func ChartRegion(fingerprint string) gomponents.Node {
	return html.Div(
		extended.Get(ChartPath(fingerprint)),
		extended.Trigger(constant.ChartRefresh),
		extended.Swap(webConstant.SwapInner),
	)
}
