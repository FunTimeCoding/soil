package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/face"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
	"strings"
)

func readHost(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.GeneralSettings(x)

	if e != nil {
		return e
	}

	v.Host = strings.Trim(
		join.Dot([]string{r.HostName, r.DomainName}),
		stringsConstant.Dot,
	)

	return nil
}
