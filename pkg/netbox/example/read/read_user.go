package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readUser(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustUserGroups(x) {
		console.Format("UserGroup: %s\n", g.Format(f))
	}

	for _, g := range n.MustUsers(x) {
		console.Format("User: %s\n", g.Format(f))
	}
}
