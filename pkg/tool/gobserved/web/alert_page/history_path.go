package alert_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func HistoryPath(fingerprint string) string {
	return join.Empty(DetailPath(fingerprint), constant.HistorySuffix)
}
