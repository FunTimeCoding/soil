package netbox

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func domainNameOverride(v string) map[string]any {
	if v == "" {
		return map[string]any{constant.DomainNameOverrideField: nil}
	}

	return map[string]any{constant.DomainNameOverrideField: v}
}
