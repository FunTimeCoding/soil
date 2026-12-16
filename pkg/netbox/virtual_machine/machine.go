package virtual_machine

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Machine struct {
	Identifier     int64
	Name           string
	Cluster        string
	Site           string
	Tenant         string
	Status         string
	Role           string
	PrimaryAddress string
	Tags           []string
	Configuration  map[string]any
	LocalContext   map[string]any
	CustomFields   map[string]any
	Raw            *netbox.VirtualMachine
}
