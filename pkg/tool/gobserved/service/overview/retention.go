package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/common/model"
	"strings"
	"time"
)

func retention(s string) (time.Duration, bool) {
	before, _, _ := strings.Cut(s, constant.RetentionSeparator)
	result, e := model.ParseDuration(strings.TrimSpace(before))

	if e != nil || result <= 0 {
		return 0, false
	}

	return time.Duration(result), true
}
