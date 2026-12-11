package mock_client

import (
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) AddNamedDatasource(
	identifier string,
	name string,
	kind string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.datasources = append(
		c.datasources,
		datasource.New(
			&models.DataSourceListItemDTO{
				UID:  identifier,
				Name: name,
				Type: kind,
			},
		),
	)
}
