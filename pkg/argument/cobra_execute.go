package argument

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/spf13/cobra"
)

func CobraExecute(c *cobra.Command) {
	c.SetFlagErrorFunc(cobraFlagError)
	x, stop := interrupt.Context()
	defer stop()
	errors.PanicOnError(c.ExecuteContext(x))
}
