package mock_client

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func (c *Client) QueryExemplar(
	x context.Context,
	_ string,
	_ time.Time,
	_ time.Time,
) ([]v1.ExemplarQueryResult, error) {
	return nil, c.Failure
}
