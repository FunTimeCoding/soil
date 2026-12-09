package goclaude

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func RunReserve(
	c face.Client,
	resumed string,
) string {
	body := client.PostReservationJSONRequestBody{}

	if resumed != "" {
		body.Session = &resumed
	}

	r, e := c.PostReservation(context.Background(), body)

	if e != nil {
		return ""
	}

	return r.Callsign
}
