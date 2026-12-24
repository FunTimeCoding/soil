package server

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func deliveryMode(d *server.Delivery) constant.Delivery {
	if d == nil {
		return ""
	}

	return constant.Delivery(*d)
}
