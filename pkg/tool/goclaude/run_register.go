package goclaude

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func RunRegister(
	x context.Context,
	c face.Client,
	session string,
	reserved string,
) string {
	body := client.PostRegisterJSONRequestBody{Session: session}

	if reserved != "" {
		body.Callsign = &reserved
	}

	r, e := c.PostRegister(x, body)

	if e != nil {
		return ""
	}

	return r.Callsign
}
