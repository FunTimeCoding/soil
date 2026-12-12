package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func setOverride(
	v *netbox.Service,
	override string,
) {
	if override == "" {
		delete(v.CustomFields, constant.DomainNameOverrideField)

		return
	}

	if v.CustomFields == nil {
		v.CustomFields = map[string]any{}
	}

	v.CustomFields[constant.DomainNameOverrideField] = override
}
