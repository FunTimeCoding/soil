package request

import "github.com/funtimecoding/soil/pkg/notation"

func (d *Datasource) UnmarshalJSON(b []byte) error {
	var name string

	if notation.DecodeBytes(b, &name) == nil {
		*d = Datasource{Name: name}

		return nil
	}

	type plain Datasource
	var result plain

	if e := notation.DecodeBytes(b, &result); e != nil {
		return e
	}

	*d = Datasource(result)

	return nil
}
