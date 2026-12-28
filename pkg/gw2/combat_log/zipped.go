package combat_log

import (
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"strings"
)

func Zipped(name string) bool {
	stem, okay := strings.CutSuffix(name, constant.ZippedLogSuffix)

	return okay && Raw(stem)
}
