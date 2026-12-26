package relational_tag

import "reflect"

func Parse(f reflect.StructField) *Tag {
	v := Read(f)

	if len(v) == 0 {
		return nil
	}

	return New(v)
}
