package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewList(items []*Value) *Value {
	return &Value{Kind: constant.ValueKindList, Items: items}
}
