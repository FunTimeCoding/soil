package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/types/service"
	"runtime"
)

func (c *Client) Services(x context.Context) ([]*service.Service, error) {
	if runtime.GOOS == constant.Darwin {
		return c.launchServices(x)
	}

	return c.unitServices(x)
}
