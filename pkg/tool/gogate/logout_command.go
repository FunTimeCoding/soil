package gogate

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gogate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogate/login"
	"github.com/spf13/cobra"
)

func logoutCommand(
	s *login.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.LogoutUsage,
		Short: "Forget the kept login and every cached token",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			found, e := s.Logout(c.Context())
			t.EmitDone(e)

			if !found {
				t.Line(constant.NotAuthenticated)

				return
			}

			t.Line(constant.LogoutConfirmation)
		},
	}
}
