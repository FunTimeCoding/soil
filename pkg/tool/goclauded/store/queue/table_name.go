package queue

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func (Entry) TableName() string {
	return constant.QueueTable
}
