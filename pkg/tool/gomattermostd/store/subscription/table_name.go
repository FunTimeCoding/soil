package subscription

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"

func (Subscription) TableName() string {
	return constant.SubscriptionTable
}
