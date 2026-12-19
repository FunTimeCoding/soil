package fritz

import (
	"context"
	"encoding/xml"
	"github.com/funtimecoding/soil/pkg/fritz/constant"
	"github.com/funtimecoding/soil/pkg/fritz/response"
)

func (c *Client) Device(x context.Context) (*response.Device, error) {
	body, e := c.call(
		x,
		constant.DevicePath,
		constant.DeviceService,
		constant.DeviceAction,
	)

	if e != nil {
		return nil, e
	}

	var result response.Device

	if f := xml.Unmarshal(body, &result); f != nil {
		return nil, f
	}

	return &result, nil
}
