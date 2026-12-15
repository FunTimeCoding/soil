package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
)

func heldTwice(
	names []string,
	kind string,
	name string,
) error {
	n := 0

	for _, v := range names {
		if v == name {
			n++
		}
	}

	if n < 2 {
		return nil
	}

	return ambiguous.Format(netboxConstant.HeldTwiceFormat, kind, name)
}
