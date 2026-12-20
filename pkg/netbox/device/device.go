package device

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Device struct {
	Identifier        int64
	Name              string
	Role              string
	Type              string
	Site              string
	Tenant            string
	Status            string
	Comment           string
	Serial            string
	PrimaryAddress    string
	ManagementAddress string
	Tags              []string
	Configuration     map[string]any
	LocalContext      map[string]any
	CustomFields      map[string]any
	Link              string
	Raw               *netbox.Device
}
