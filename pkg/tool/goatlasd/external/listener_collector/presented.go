package listener_collector

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"slices"
)

func Presented(
	l *gateway_listener.Listener,
	certificates []certificate.Certificate,
) *certificate.Certificate {
	for _, c := range certificates {
		if l.Secret == "" && slices.Contains(c.Hosts, l.Host) {
			return &c
		}

		if l.Secret != "" && c.Secret == l.Secret &&
			c.Namespace == l.SecretNamespace {
			return &c
		}
	}

	return nil
}
