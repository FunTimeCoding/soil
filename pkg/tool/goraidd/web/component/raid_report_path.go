package component

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
)

func RaidReportPath(identifier uint) string {
	return join.Empty(RaidPath(identifier), constant.ReportSuffix)
}
