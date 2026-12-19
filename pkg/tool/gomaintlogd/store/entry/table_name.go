package entry

import "github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"

func (e *Entry) TableName() string {
	return constant.EntryTable
}
