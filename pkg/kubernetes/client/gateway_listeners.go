package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) GatewayListeners(
	x context.Context,
) ([]*gateway_listener.Listener, error) {
	list, e := c.dynamic.Resource(constant.GatewayGVR).List(x, v1.ListOptions{})

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []*gateway_listener.Listener

	for _, g := range list.Items {
		listeners, f := objectSlice(
			g.Object,
			constant.SpecField,
			constant.ListenersField,
		)

		if f != nil {
			return nil, f
		}

		for _, o := range listeners {
			l, h := certificateListener(g.GetNamespace(), g.GetName(), o)

			if h != nil {
				return nil, h
			}

			if l != nil {
				result = append(result, l)
			}
		}
	}

	return result, nil
}
