package dashboard

import "github.com/grafana/grafana-openapi-client-go/models"

func NewSlice(v models.HitList) []*Dashboard {
	var result []*Dashboard

	for _, h := range v {
		result = append(result, New(h))
	}

	return result
}
