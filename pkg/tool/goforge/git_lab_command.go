package goforge

import (
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func gitLabCommand() *cobra.Command {
	result := &cobra.Command{
		Use:   constant.GitLabUsage,
		Short: "GitLab checks",
	}
	result.AddCommand(gitLabJobCommand())

	return result
}
