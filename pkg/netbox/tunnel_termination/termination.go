package tunnel_termination

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Termination struct {
	Identifier            int64
	TerminationType       string
	TerminationIdentifier int64
	Role                  string
	Raw                   *netbox.TunnelTermination
}
