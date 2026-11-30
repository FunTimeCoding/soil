package option

func New() *Alertmanager {
	return &Alertmanager{Prometheus: BuildPrometheus}
}
