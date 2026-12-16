package gazetteer

import (
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"strings"
)

func (s *Gazetteer) addAssigned(a *client.Address) {
	if a == nil {
		return
	}

	holder := a.Device

	if holder == nil {
		holder = a.VirtualMachine
	}

	if holder == nil {
		return
	}

	p, okay := s.place[strings.ToLower(*holder)]

	if !okay {
		return
	}

	key, _, _ := strings.Cut(a.Address, "/")

	if _, taken := s.address[key]; !taken {
		s.address[key] = p
	}
}
