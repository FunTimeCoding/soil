package observability_instance

func (i *Instance) InstanceHost() string {
	switch {
	case i.Prometheus != nil:
		return i.Prometheus.Host
	case i.Alertmanager != nil:
		return i.Alertmanager.Host
	case i.Grafana != nil:
		return i.Grafana.Host
	}

	return ""
}
