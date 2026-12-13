package overview

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"

func (o *Overview) FindAlert(fingerprint string) (*alert.Alert, string) {
	for _, a := range o.Alerts {
		if a.Fingerprint == fingerprint {
			return a, o.AlertOrigin[fingerprint]
		}
	}

	return nil, ""
}
