package client

import "cmp"

func field(
	o map[string]any,
	name string,
	fallback string,
) string {
	v, _ := o[name].(string)

	return cmp.Or(v, fallback)
}
