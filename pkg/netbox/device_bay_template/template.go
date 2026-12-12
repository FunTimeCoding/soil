package device_bay_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Template struct {
	Identifier int64
	Model      string
	Raw        *netbox.DeviceBayTemplate
}
