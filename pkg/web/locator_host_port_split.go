package web

import "github.com/funtimecoding/soil/pkg/integers"

func LocatorHostPortSplit(s string) (string, int) {
	u := ParseLocator(s)

	return u.Hostname(), integers.MustParse(u.Port())
}
