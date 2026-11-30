package goforge

import (
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitLabCommand(c *Clients) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.GitLabUsage,
		Short: "GitLab checks",
	}
	result.AddCommand(gitLabJobCommand(c))

	return result
}
