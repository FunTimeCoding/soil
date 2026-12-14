package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"maragu.dev/gomponents"
)

func HistoryUnanswered() gomponents.Node {
	return absent(constant.HistoryUnreachable)
}
