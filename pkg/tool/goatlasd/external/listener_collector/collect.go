package listener_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
	"net"
	"strconv"
	"time"
)

func (c *Collector) Collect(
	x context.Context,
) ([]*certificate_endpoint.Endpoint, error) {
	var listeners []*gateway_listener.Listener
	var routes []*gateway_route.Route
	var certificates []certificate.Certificate
	e := c.guard.Attempt(
		x,
		func(y context.Context) error {
			var f error

			if listeners, f = c.kubernetes.GatewayListeners(y); f != nil {
				return f
			}

			if routes, f = c.kubernetes.GatewayRoutes(y); f != nil {
				return f
			}

			certificates, f = c.kubernetes.Certificates(y)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*certificate_endpoint.Endpoint
	seen := map[string]bool{}
	now := time.Now()

	for _, l := range listeners {
		target := Target(l, routes)

		if target == "" {
			c.logger.Plain(
				constant.UntargetedListenerFormat,
				l.Namespace,
				l.Gateway,
				l.Name,
				l.Host,
			)

			continue
		}

		dialed := net.JoinHostPort(target, strconv.Itoa(l.Port))

		if seen[dialed] {
			continue
		}

		seen[dialed] = true
		p := certificate_endpoint.New(c.Source(), target, l.Port, now)

		if v := Presented(l, certificates); v != nil {
			p.WithCertificate(v.Namespace, v.Name)
		}

		result = append(result, p)
	}

	return result, nil
}
