package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"maragu.dev/gomponents"
)

func Unanswered() gomponents.Node {
	return absent(constant.ChartUnreachable)
}
