package goforge

import (
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitHubCommand() *cobra.Command {
	result := &cobra.Command{
		Use:   constant.GitHubUsage,
		Short: "GitHub checks",
	}
	result.AddCommand(gitHubJobCommand())
	result.AddCommand(gitHubPullRequestCommand())

	return result
}
