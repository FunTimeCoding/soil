package datasource

import "github.com/grafana/grafana-openapi-client-go/models"

func NewSlice(v models.DataSourceList) []*Datasource {
	var result []*Datasource

	for _, d := range v {
		result = append(result, New(d))
	}

	return result
}
