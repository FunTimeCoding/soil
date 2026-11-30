package goatlassian

import (
	"context"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func listOpenIssues(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var asNotation bool
	var all bool
	result := &cobra.Command{
		Use:   "list-open-issues [project-key]",
		Short: "List open Jira issues, newest first, in a project or the daemon's projects",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			project := ""

			if len(arguments) > 0 {
				project = arguments[0]
			}

			v, e := c.ListOpenIssues(context.Background(), project)

			if !asNotation {
				t.EmitValue(v, e)

				return
			}

			if e != nil {
				t.EmitValue(v, e)

				return
			}

			printOpenIssues(v, all)
		},
	}
	f := result.Flags()
	f.BoolVar(
		&asNotation,
		argumentConstant.Notation,
		false,
		"Monitor report for gomonitor",
	)
	f.BoolVar(&all, argumentConstant.All, false, "Include filtered in output")

	return result
}
