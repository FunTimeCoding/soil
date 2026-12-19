package claim

import "github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"

func (Claim) TableName() string {
	return constant.ClaimTable
}
