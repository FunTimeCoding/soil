package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_assignment"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/face"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) assignmentFields(
	x context.Context,
	q face.Assignable,
	a *configuration_assignment.Assignment,
) error {
	roles, e := resolveIdentifiers(
		x,
		a.Roles,
		c.DeviceRole,
		func(v *device_role.Role) int64 { return v.Identifier },
	)

	if e != nil {
		return e
	}

	clusters, e := resolveIdentifiers(
		x,
		a.Clusters,
		c.Cluster,
		func(v *cluster.Cluster) int64 { return v.Identifier },
	)

	if e != nil {
		return e
	}

	platforms, e := resolveIdentifiers(
		x,
		a.Platforms,
		c.Platform,
		func(v *platform.Platform) int64 { return v.Identifier },
	)

	if e != nil {
		return e
	}

	sites, e := resolveIdentifiers(
		x,
		a.Sites,
		c.Site,
		func(v *site.Site) int64 { return v.Identifier },
	)

	if e != nil {
		return e
	}

	tenants, e := resolveIdentifiers(
		x,
		a.Tenants,
		c.Tenant,
		func(v *tenant.Tenant) int64 { return v.Identifier },
	)

	if e != nil {
		return e
	}

	tags := []string{}

	for _, n := range a.Tags {
		t, f := c.Tag(x, n)

		if f != nil {
			return f
		}

		tags = append(tags, t.Raw.GetSlug())
	}

	q.SetRoles(roles)
	q.SetClusters(clusters)
	q.SetPlatforms(platforms)
	q.SetSites(sites)
	q.SetTenants(tenants)
	q.SetTags(tags)

	return nil
}
