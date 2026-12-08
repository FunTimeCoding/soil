package example

import "github.com/funtimecoding/soil/pkg/console"

func Gradient() {
	c := console.Gradient("#00ff00", "#ff0000", 250)

	for i := range len(c) {
		console.Format("%s", c[i]("W"))
	}

	console.Line()
}
