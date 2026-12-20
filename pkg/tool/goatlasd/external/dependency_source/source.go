package dependency_source

import "github.com/funtimecoding/soil/pkg/prometheus"

type Source struct {
	client *prometheus.Client
}
