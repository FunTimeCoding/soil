package datasource

import "github.com/grafana/grafana-openapi-client-go/models"

type Datasource struct {
	Identifier string
	Name       string
	Type       string
	Default    bool
	Raw        *models.DataSourceListItemDTO
}
