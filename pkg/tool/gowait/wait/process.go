package wait

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gowait/constant"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait/option"
	"time"
)

func Process(x context.Context, o *option.Wait) {
	start := time.Now()
	attempt := 0

	for {
		attempt++

		if o.Verbose {
			console.Format("Check %d\n", attempt)
		}

		r := run.New().NoPanic()
		r.Start(x, "pgrep", "-f", o.Process)

		if r.Error != nil {
			console.Format(
				"Done after %v\n",
				time.Since(start).Round(time.Second),
			)

			return
		}

		if o.Verbose {
			console.Format(
				"Running: %s",
				run.New().Start(x, "pgrep", "-fa", o.Process),
			)
		}

		if time.Since(start) > o.Timeout {
			panic(fmt.Sprintf("timeout after %v", o.Timeout))
		}

		time.Sleep(constant.Interval)
	}
}
