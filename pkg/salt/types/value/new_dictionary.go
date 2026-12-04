package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewDictionary(
	entries map[string]*Value,
	partial bool,
	collected []string,
) *Value {
	return &Value{
		Kind:      constant.ValueKindDictionary,
		Entries:   entries,
		Partial:   partial,
		Collected: collected,
	}
}
