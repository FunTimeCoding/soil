package goforge

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/gitlab/check/job"
	"github.com/funtimecoding/soil/pkg/gitlab/check/job/option"
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitLabJobCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.JobUsage,
		Short: "GitLab CI jobs that need attention",
		Args:  cobra.NoArgs,
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			l := c.GitLab(gitlab.WithVerbose(o.Verbose))
			defer l.Close()
			job.Check(m.Context(), o, l)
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
