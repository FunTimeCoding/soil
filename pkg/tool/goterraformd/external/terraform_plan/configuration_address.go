package terraform_plan

import "github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"

func configurationAddress(address string) string {
	return constant.InstanceKey.ReplaceAllString(address, "")
}
