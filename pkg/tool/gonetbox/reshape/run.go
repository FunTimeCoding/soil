package reshape

import (
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape/option"
	"os"
)

func Run(o *option.Option) error {
	content, e := os.ReadFile(o.Source)

	if e != nil {
		return e
	}

	result, f := Reshape(content)

	if f != nil {
		return f
	}

	return os.WriteFile(o.Output, result, 0o644)
}
