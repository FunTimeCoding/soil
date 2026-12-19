package collect

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func loopCheck(
	x context.Context,
	t time.Time,
	collectors []string,
) {
	console.Format("Time: %s\n", t.Format(timeConstant.DateMinute))
	Check(x, false, false, collectors)
}
