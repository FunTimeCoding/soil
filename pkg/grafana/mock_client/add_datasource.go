package mock_client

import (
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) AddDatasource(
	identifier string,
	kind string,
	isDefault bool,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.datasources = append(
		c.datasources,
		datasource.New(
			&models.DataSourceListItemDTO{
				UID:       identifier,
				Name:      identifier,
				Type:      kind,
				IsDefault: isDefault,
			},
		),
	)
}
