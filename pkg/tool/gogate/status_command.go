package gogate

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gogate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogate/sign_in"
	"github.com/spf13/cobra"
)

func statusCommand(
	s *sign_in.SignIn,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.StatusUsage,
		Short: "Show who is signed in, as gate answers it",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			name, since, e := s.Status(c.Context())
			t.EmitDone(e)
			t.Line(
				fmt.Sprintf(
					constant.StatusFormat,
					name,
					since.Local().Format(constant.SessionStartLayout),
				),
			)
		},
	}
}
