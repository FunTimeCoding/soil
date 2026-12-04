package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

type Value struct {
	Kind      constant.ValueKind
	Text      string
	Number    float64
	Integer   bool
	Boolean   bool
	Items     []*Value
	Entries   map[string]*Value
	Partial   bool
	Collected []string
}
