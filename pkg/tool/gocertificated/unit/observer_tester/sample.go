package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"maps"
)

func (o *Tester) Sample(
	name string,
	extra map[string]string,
) float64 {
	o.t.Helper()
	label := map[string]string{
		"target":                "alfa.example",
		"port":                  "8443",
		"certificate":           "bravo",
		"certificate_namespace": "charlie",
	}
	maps.Copy(label, extra)

	return metric_tester.New(o.t).Sample(o.registry, name, label)
}
