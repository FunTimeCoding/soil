package remediation_concern

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
)

func reason(
	i *remediation_item.Item,
	stale map[string]bool,
) string {
	var hosts []string

	for _, h := range i.Hosts {
		if !stale[h] {
			hosts = append(hosts, h)
		}
	}

	if len(hosts) == 0 {
		return ""
	}

	if i.Kind == constant.RemediationReboot {
		return fmt.Sprintf(constant.OverdueRebootFormat, hosts[0])
	}

	return fmt.Sprintf(
		constant.OverdueUpgradeFormat,
		i.Source,
		join.CommaSpace(hosts),
	)
}
