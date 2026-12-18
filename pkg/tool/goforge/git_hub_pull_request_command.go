package goforge

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/github/check/pull_request"
	"github.com/funtimecoding/soil/pkg/github/check/pull_request/option"
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitHubPullRequestCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.PullRequestUsage,
		Short: "GitHub pull requests that need attention",
		Args:  cobra.NoArgs,
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			h := c.GitHub()
			defer h.Close()
			pull_request.Check(m.Context(), o, h)
		},
	}
	f := result.Flags()
	f.BoolVar(&o.Notation, argumentConstant.Notation, false, "JSON output")
	f.BoolVar(&o.All, argumentConstant.All, false, "Include filtered in output")
	f.BoolVar(&o.Verbose, argumentConstant.Verbose, false, "Verbose output")

	return result
}
