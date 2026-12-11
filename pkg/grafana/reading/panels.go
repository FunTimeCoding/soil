package reading

import "github.com/funtimecoding/soil/pkg/grafana/request"

func Panels(d *request.Dashboard) []*request.Panel {
	var result []*request.Panel

	for _, p := range d.Panels {
		result = append(result, p)
		result = append(result, p.Panels...)
	}

	return result
}
