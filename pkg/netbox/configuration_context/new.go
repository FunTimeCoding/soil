package configuration_context

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ConfigContext) *Context {
	payload, _ := v.Data.(map[string]any)

	return &Context{
		Identifier:  v.Id,
		Name:        v.Name,
		Weight:      v.GetWeight(),
		Description: v.GetDescription(),
		Active:      v.GetIsActive(),
		Payload:     payload,
		Roles:       names(v.Roles),
		Clusters:    names(v.Clusters),
		Platforms:   names(v.Platforms),
		Sites:       names(v.Sites),
		Tenants:     names(v.Tenants),
		Tags:        v.Tags,
		Raw:         v,
	}
}
