package gogate

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gogate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogate/login"
	"github.com/spf13/cobra"
)

func loginCommand(
	s *login.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.LoginUsage,
		Short: "Log in through gate in the browser, once for every command-line tool",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			name, e := s.Login(c.Context())
			t.EmitDone(e)
			t.Line(fmt.Sprintf(constant.AuthenticatedFormat, name))
		},
	}
}
