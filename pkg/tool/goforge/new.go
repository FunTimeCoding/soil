package goforge

import (
	"github.com/funtimecoding/soil/pkg/tool/goforge/constant"
	"github.com/spf13/cobra"
)

func New(c *Clients) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(gitHubCommand(c))
	result.AddCommand(gitLabCommand(c))

	return result
}
