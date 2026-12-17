package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/spf13/cobra"
	"os"
	"syscall"
	"testing"
)

func TestRootReachesCobraCommandInterruptible(t *testing.T) {
	c := &cobra.Command{
		Use: "probe",
		RunE: func(c *cobra.Command, _ []string) error {
			assert.FatalOnError(t, syscall.Kill(os.Getpid(), syscall.SIGINT))
			<-c.Context().Done()

			return c.Context().Err()
		},
	}
	c.SetArgs([]string{})
	defer func() { assert.True(t, errors.Interrupted(recover())) }()
	interrupt.Run(func(x context.Context) { argument.CobraExecute(x, c) })
	t.Fatal("an interrupted command returned without panicking")
}
