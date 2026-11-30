package goforge

import (
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitHubCommand(c *Clients) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.GitHubUsage,
		Short: "GitHub checks",
	}
	result.AddCommand(gitHubJobCommand(c))
	result.AddCommand(gitHubPullRequestCommand(c))

	return result
}
