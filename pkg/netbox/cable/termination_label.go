package cable

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func terminationLabel(terminations []netbox.GenericObject) string {
	if len(terminations) == 0 {
		return ""
	}

	t := terminations[0]
	o, okay := t.Object.(map[string]any)

	if !okay {
		return fmt.Sprintf("%s #%d", t.ObjectType, t.ObjectId)
	}

	name, _ := o[constant.NameField].(string)
	d, okay1 := o[constant.DeviceField].(map[string]any)

	if !okay1 {
		return name
	}

	deviceName, _ := d[constant.NameField].(string)

	return fmt.Sprintf("%s %s", deviceName, name)
}
