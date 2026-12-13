package overview

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"

func (o *Overview) Siblings(a *alert.Alert) []*alert.Alert {
	var result []*alert.Alert

	for _, v := range o.Alerts {
		if v.Name == a.Name && v.Fingerprint != a.Fingerprint {
			result = append(result, v)
		}
	}

	return result
}
