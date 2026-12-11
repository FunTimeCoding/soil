package request

import "github.com/funtimecoding/soil/pkg/grafana/constant"

func (d *Datasource) Mixed() bool {
	return d.Identifier == constant.MixedDatasource ||
		d.Name == constant.MixedDatasource
}
