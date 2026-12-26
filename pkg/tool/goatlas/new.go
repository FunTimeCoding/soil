package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(listWorkloads(c, t))
	result.AddCommand(listHosts(c, t))
	result.AddCommand(listLeases(c, t))
	result.AddCommand(listDependencies(c, t))
	result.AddCommand(listCertificateEndpoints(c, t))

	return result
}
