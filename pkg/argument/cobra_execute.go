package argument

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/spf13/cobra"
)

func CobraExecute(
	x context.Context,
	c *cobra.Command,
) {
	c.SetFlagErrorFunc(cobraFlagError)
	errors.PanicOnError(c.ExecuteContext(x))
}
