package option

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func BuildAlertmanager() func(*observability_instance.Instance) (face.AlertmanagerClient, error) {
	return func(i *observability_instance.Instance) (face.AlertmanagerClient, error) {
		c := i.Alertmanager

		if c == nil {
			return nil, not_found.Format(
				"instance %s has no alertmanager",
				i.Name,
			)
		}

		var o []alertmanager.Option

		if l := c.Link; l.Host != "" {
			o = append(o, alertmanager.WithLink(l.Host, l.Port, l.Secure))
		}

		return alertmanager.New(
			c.Host,
			c.Port,
			c.Secure,
			c.User,
			c.Password,
			o...,
		), nil
	}
}
