package ansible_event

import "github.com/funtimecoding/soil/pkg/notation"

func (o *Outcome) UnmarshalJSON(b []byte) error {
	type plain Outcome
	var typed plain

	if e := notation.DecodeBytes(b, &typed); e != nil {
		return e
	}

	var fields map[string]any

	if e := notation.DecodeBytes(b, &fields); e != nil {
		return e
	}

	*o = Outcome(typed)
	o.Fields = fields

	return nil
}
