package configuration_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Context struct {
	Identifier  int64
	Name        string
	Weight      int32
	Description string
	Active      bool
	Payload     map[string]any
	Roles       []string
	Clusters    []string
	Platforms   []string
	Sites       []string
	Tenants     []string
	Tags        []string
	Raw         *netbox.ConfigContext
}
