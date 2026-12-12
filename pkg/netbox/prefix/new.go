package prefix

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(p *netbox.Prefix) *Prefix {
	return &Prefix{
		Identifier:  p.GetId(),
		Name:        p.GetDisplay(),
		Description: p.GetDescription(),
		Raw:         p,
	}
}
