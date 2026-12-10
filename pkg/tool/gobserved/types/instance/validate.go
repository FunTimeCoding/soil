package instance

import "fmt"

func (i *Instance) Validate() error {
	if i.Prometheus == nil && i.Alertmanager == nil && i.Grafana == nil {
		return fmt.Errorf(
			"instance %s names no prometheus, alertmanager or grafana",
			i.Name,
		)
	}

	if i.Grafana != nil && i.Grafana.Owned && !i.Grafana.Writes() {
		return fmt.Errorf(
			"instance %s owns its grafana but names no dashboard directory",
			i.Name,
		)
	}

	return nil
}
