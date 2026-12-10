package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readTenant(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustTenantGroups(x) {
		console.Format("TenantGroup: %s\n", g.Format(f))
	}

	for _, t := range n.MustTenants(x) {
		console.Format("Tenant: %s\n", t.Format(f))
	}

	for _, g := range n.MustContactGroups(x) {
		console.Format("ContactGroup: %s\n", g.Format(f))
	}

	for _, r := range n.MustContactRoles(x) {
		console.Format("ContactRole: %s\n", r.Format(f))
	}

	for _, c := range n.MustContacts(x) {
		console.Format("Contact: %s\n", c.Format(f))
	}
}
