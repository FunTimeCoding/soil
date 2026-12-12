package netbox

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"slices"
)

func checkProtocol(v string) error {
	if slices.Contains(constant.ServiceProtocols, v) {
		return nil
	}

	return validation.New(constant.ProtocolUnknown, v)
}
