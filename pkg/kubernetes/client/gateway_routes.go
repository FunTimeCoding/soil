package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (c *Client) GatewayRoutes(
	x context.Context,
) ([]*gateway_route.Route, error) {
	list, e := c.dynamic.Resource(constant.GatewayRouteGVR).List(
		x,
		v1.ListOptions{},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []*gateway_route.Route

	for _, i := range list.Items {
		hosts, _, f := unstructured.NestedStringSlice(
			i.Object,
			constant.SpecField,
			constant.RouteHostsField,
		)

		if f != nil {
			return nil, f
		}

		r := gateway_route.New(i.GetNamespace(), i.GetName(), hosts...)
		parents, g := objectSlice(
			i.Object,
			constant.SpecField,
			constant.ParentReferencesField,
		)

		if g != nil {
			return nil, g
		}

		for _, p := range parents {
			r.AddParent(
				field(p, constant.NamespaceField, i.GetNamespace()),
				field(p, constant.NameField, ""),
				field(p, constant.SectionField, ""),
			)
		}

		result = append(result, r)
	}

	return result, nil
}
