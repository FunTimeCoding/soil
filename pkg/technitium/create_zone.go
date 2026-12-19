package technitium

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/technitium/response"
	"net/url"
)

func (c *Client) CreateZone(
	x context.Context,
	name string,
	zoneType string,
) (string, error) {
	var result response.CreateZone

	return result.Domain, c.get(
		x,
		fmt.Sprintf(
			"/zones/create?zone=%s&type=%s",
			url.QueryEscape(name),
			url.QueryEscape(zoneType),
		),
		&result,
	)
}
