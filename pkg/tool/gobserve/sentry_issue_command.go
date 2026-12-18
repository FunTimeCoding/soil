package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/issue/option"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func sentryIssueCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.IssueUsage,
		Short: "Sentry issues, or one issue's details by its short identifier",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			m *cobra.Command,
			arguments []string,
		) {
			o.Organization = t.Required(errorsConstant.OrganizationEnvironment)
			s := c.Sentry()
			defer s.Close()

			if len(arguments) > 0 {
				showIssue(m.Context(), s, o.Organization, arguments[0])

				return
			}

			o.Projects = split.Comma(
				t.Required(errorsConstant.ProjectEnvironment),
			)
			issue.Check(m.Context(), o, s)
		},
	}
	f := result.Flags()
	f.BoolVar(
		&o.Copyable,
		argumentConstant.Copyable,
		false,
		constant.CopyableUsage,
	)
	f.BoolVar(&o.Notation, argumentConstant.Notation, false, "JSON output")
	f.BoolVar(&o.All, argumentConstant.All, false, "Include filtered in output")
	f.BoolVar(&o.Verbose, argumentConstant.Verbose, false, "Verbose output")

	return result
}
