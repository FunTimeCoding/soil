package dashboard

import "github.com/grafana/grafana-openapi-client-go/models"

func New(v *models.Hit) *Dashboard {
	return &Dashboard{
		Identifier: v.UID,
		Title:      v.Title,
		Tags:       v.Tags,
		Raw:        v,
	}
}
