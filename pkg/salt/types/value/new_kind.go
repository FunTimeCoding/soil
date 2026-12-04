package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewKind(k constant.ValueKind) *Value {
	return &Value{Kind: k}
}
