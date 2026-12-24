package tool_call

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func (Call) TableName() string {
	return constant.ToolCallTable
}
