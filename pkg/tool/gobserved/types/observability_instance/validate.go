package observability_instance

import "fmt"

func (i *Instance) Validate() error {
	if i.Prometheus == nil &&
		i.Alertmanager == nil &&
		i.Grafana == nil &&
		i.Loki == nil {
		return fmt.Errorf(
			"instance %s names no prometheus, alertmanager, grafana or loki",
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
