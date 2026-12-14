package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func LogRegion(fingerprint string) gomponents.Node {
	return html.Div(
		extended.Get(LogPath(fingerprint)),
		extended.Trigger(constant.AlertLogRefresh),
		extended.Swap(webConstant.SwapInner),
	)
}
