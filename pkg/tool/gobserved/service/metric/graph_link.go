package metric

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (s *Service) GraphLink(
	instance string,
	expression string,
) (string, error) {
	i, okay := s.inventory.Find(instance)

	if !okay {
		return "", not_found.New(inventoryConstant.InstanceKind, instance)
	}

	if i.Prometheus == nil {
		return "", not_found.Format(constant.MissingPrometheusFormat, instance)
	}

	l := i.Prometheus.LinkEndpoint()

	return prometheus.GraphLocator(
		locator.NewEndpoint(l.Host, l.Port, l.Secure),
		expression,
	).String(), nil
}
