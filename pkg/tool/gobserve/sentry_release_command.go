package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/release"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/release/option"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func sentryReleaseCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.ReleaseUsage,
		Short: "Sentry releases, newest first",
		Args:  cobra.NoArgs,
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			o.Organization = t.Required(errorsConstant.OrganizationEnvironment)
			s := c.Sentry()
			defer s.Close()
			release.Check(m.Context(), o, s)
		},
	}
	f := result.Flags()
	f.StringVar(
		&o.Query,
		argumentConstant.Filter,
		"",
		"Filter releases by version",
	)
	f.IntVarP(
		&o.Limit,
		argumentConstant.Limit,
		"n",
		0,
		"Maximum number of releases, Sentry's page size when unset",
	)

	return result
}
