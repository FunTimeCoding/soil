package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) MustStatus(x context.Context) *models.AlertmanagerStatus {
	result, e := c.Status(x)
	errors.PanicOnError(e)

	return result
}
