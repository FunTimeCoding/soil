package goproxmox

import (
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/face"
	"github.com/spf13/cobra"
)

func New(
	v face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	c := command_context.New(v, t)
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.PersistentFlags().StringVar(
		c.Instance(),
		inventoryConstant.InstanceFlag,
		"",
		inventoryConstant.InstanceUsage,
	)
	result.AddCommand(listInstances(c))
	result.AddCommand(listNodes(c))
	result.AddCommand(getNodeStatus(c))
	result.AddCommand(listMachines(c))
	result.AddCommand(getMachine(c))
	result.AddCommand(deriveHardwareAddress(c))
	result.AddCommand(createMachine(c))
	result.AddCommand(updateMachine(c))
	result.AddCommand(cloneMachine(c))
	result.AddCommand(deleteMachine(c))
	result.AddCommand(startMachine(c))
	result.AddCommand(stopMachine(c))
	result.AddCommand(shutdownMachine(c))
	result.AddCommand(resetMachine(c))
	result.AddCommand(reconcile(c))
	result.AddCommand(listSnapshots(c))
	result.AddCommand(createSnapshot(c))
	result.AddCommand(rollbackSnapshot(c))
	result.AddCommand(deleteSnapshot(c))
	result.AddCommand(listContainers(c))
	result.AddCommand(getContainer(c))
	result.AddCommand(startContainer(c))
	result.AddCommand(stopContainer(c))
	result.AddCommand(shutdownContainer(c))
	result.AddCommand(listContainerSnapshots(c))
	result.AddCommand(createContainerSnapshot(c))
	result.AddCommand(rollbackContainerSnapshot(c))
	result.AddCommand(deleteContainerSnapshot(c))
	result.AddCommand(listNetworks(c))
	result.AddCommand(listStorages(c))
	result.AddCommand(listStorageContent(c))
	result.AddCommand(downloadLocator(c))
	result.AddCommand(createSnippet(c))
	result.AddCommand(getSnippet(c))
	result.AddCommand(listSnippets(c))
	result.AddCommand(deleteSnippet(c))

	return result
}
