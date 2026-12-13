package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"time"
)

func spanLabel(d time.Duration) string {
	if d%constant.Week == 0 {
		return fmt.Sprintf("%dw", d/constant.Week)
	}

	if d%(24*time.Hour) == 0 {
		return fmt.Sprintf("%dd", d/(24*time.Hour))
	}

	return fmt.Sprintf("%dh", d/time.Hour)
}
