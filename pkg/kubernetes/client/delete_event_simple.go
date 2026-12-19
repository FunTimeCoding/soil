package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) DeleteEventSimple(x context.Context, v *event.Event) error {
	f := filter.New()
	f.AddClusters(v.Cluster)
	f.AddNamespaces(v.Namespace)
	f.AddNames(v.Name)

	return c.DeleteEvent(x, f)
}
