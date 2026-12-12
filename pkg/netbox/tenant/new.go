package tenant

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func New(t *netbox.Tenant) *Tenant {
	result := &Tenant{
		Identifier: t.GetId(),
		Name:       t.GetName(),
		Slug:       t.GetSlug(),
		Raw:        t,
	}

	if t.Group.IsSet() {
		result.Group = t.Group.Get().GetName()
	} else {
		result.Group = constant.NoGroup
	}

	return result
}
