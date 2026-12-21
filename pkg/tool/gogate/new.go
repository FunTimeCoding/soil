package gogate

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gogate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogate/login"
	"github.com/spf13/cobra"
)

func New(
	s *login.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(loginCommand(s, t))
	result.AddCommand(statusCommand(s, t))
	result.AddCommand(logoutCommand(s, t))

	return result
}
