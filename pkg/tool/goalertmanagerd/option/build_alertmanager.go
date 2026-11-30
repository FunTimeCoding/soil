package option

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/goalertmanagerd/types/instance"
)

func BuildAlertmanager(
	author string,
) func(*instance.Instance) (face.AlertmanagerClient, error) {
	return func(i *instance.Instance) (face.AlertmanagerClient, error) {
		o := []alertmanager.Option{alertmanager.WithAuthor(author)}

		if l := i.Alertmanager.Link; l.Host != "" {
			o = append(o, alertmanager.WithLink(l.Host, l.Port, l.Secure))
		}

		return alertmanager.New(
			i.Alertmanager.Host,
			i.Alertmanager.Port,
			i.Alertmanager.Secure,
			i.Alertmanager.User,
			i.Alertmanager.Password,
			o...,
		), nil
	}
}
