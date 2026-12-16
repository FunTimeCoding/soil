package dependency

import "github.com/funtimecoding/soil/pkg/prometheus"

type Source struct {
	client *prometheus.Client
}
