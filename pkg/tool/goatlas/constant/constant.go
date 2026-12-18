package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"goatlas",
	"Architecture documentation - what runs on which machine",
	"goatlas <command>",
)

const (
	HostArgument    = "host"
	HostUsage       = "Restrict to one device or virtual machine"
	SourceArgument  = "source"
	SourceUsage     = "Restrict to workloads seen by this source"
	PackageArgument = "package"
	PackageUsage    = "Restrict to workloads carrying this package"

	UnclaimedArgument = "unclaimed"
	UnclaimedUsage    = "Only hosts that resolve to no inventory object"
)
