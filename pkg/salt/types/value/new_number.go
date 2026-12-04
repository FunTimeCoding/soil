package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewNumber(
	number float64,
	integer bool,
) *Value {
	return &Value{
		Kind:    constant.ValueKindNumber,
		Number:  number,
		Integer: integer,
	}
}
