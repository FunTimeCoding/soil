package goclaude

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func RunReserve(
	x context.Context,
	c face.Client,
	resumed string,
) string {
	body := client.PostReservationJSONRequestBody{}

	if resumed != "" {
		body.Session = &resumed
	}

	r, e := c.PostReservation(x, body)

	if e != nil {
		return ""
	}

	return r.Callsign
}
