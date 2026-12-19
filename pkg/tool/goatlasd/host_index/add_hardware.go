package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"strings"
)

func (s *Index) addHardware(v *client.PhysicalAddressOwner) {
	if v.ObjectKind == nil || v.ObjectIdentifier == nil ||
		v.ObjectName == nil {
		return
	}

	s.hardware[strings.ToLower(v.Address)] = host.New(
		*v.ObjectKind,
		*v.ObjectIdentifier,
		*v.ObjectName,
	)
}
