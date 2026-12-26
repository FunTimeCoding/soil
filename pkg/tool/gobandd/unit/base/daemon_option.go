package base

import (
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

func (s *Server) daemonOption() *option.Band {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Engine = func(i *band_instance.Instance) (face.BandClient, error) {
		return s.Instance(i.Name), nil
	}

	if s.Netbox != nil {
		result.Netbox = func() netbox.Client { return s.Netbox }
	}

	return result
}
