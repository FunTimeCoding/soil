package base

import (
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

func (s *Server) daemonOption() *option.Band {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Engine = func(i *instance.Instance) (face.BandClient, error) {
		return s.Instance(i.Name), nil
	}

	if s.Netbox != nil {
		result.Netbox = func() netbox.Client { return s.Netbox }
	}

	return result
}
