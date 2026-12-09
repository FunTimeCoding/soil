package datasource

import "github.com/grafana/grafana-openapi-client-go/models"

func New(v *models.DataSourceListItemDTO) *Datasource {
	return &Datasource{
		Identifier: v.UID,
		Name:       v.Name,
		Type:       v.Type,
		Default:    v.IsDefault,
		Raw:        v,
	}
}
