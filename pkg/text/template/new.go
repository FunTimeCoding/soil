package template

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"text/template"
)

func New(
	name string,
	t string,
) *template.Template {
	result, e := template.New(name).Parse(t)
	errors.Panic(e)

	return result
}
