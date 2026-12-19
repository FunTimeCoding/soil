package wait

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait/option"
)

func Run(x context.Context, o *option.Wait) error {
	if o.Locator != "" {
		return Locator(x, o)
	} else if o.File != "" {
		File(o)
	} else if o.Process != "" {
		Process(x, o)
	}

	return nil
}
