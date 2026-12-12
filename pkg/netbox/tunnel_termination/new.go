package tunnel_termination

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.TunnelTermination) *Termination {
	return &Termination{
		Identifier:            v.GetId(),
		TerminationType:       v.GetTerminationType(),
		TerminationIdentifier: v.GetTerminationId(),
		Role:                  string(v.Role.GetValue()),
		Raw:                   v,
	}
}
