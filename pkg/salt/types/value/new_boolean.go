package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewBoolean(b bool) *Value {
	return &Value{Kind: constant.ValueKindBoolean, Boolean: b}
}
