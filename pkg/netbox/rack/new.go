package rack

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/helper"
)

func New(v *netbox.Rack) *Rack {
	return &Rack{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Link:       helper.ToWebLink(v.GetUrl()),
		Raw:        v,
	}
}
