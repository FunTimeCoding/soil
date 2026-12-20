package subscription

import "github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"

func (Subscription) TableName() string {
	return constant.SubscriptionTable
}
