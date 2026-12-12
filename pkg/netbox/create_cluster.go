package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreateCluster(
	x context.Context,
	name string,
	t *cluster_type.Type,
	s *site.Site,
) (*cluster.Cluster, error) {
	q := netbox.NewWritableClusterRequest(name, t.Identifier)
	q.SetScopeType("dcim.site")
	q.SetScopeId(s.Identifier)
	q.SetStatus(netbox.BULKCLUSTERREQUESTSTATUS_ACTIVE)
	result, _, e := c.client.VirtualizationAPI.VirtualizationClustersCreate(
		x,
	).WritableClusterRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cluster.New(result), nil
}
