package example

import "github.com/funtimecoding/soil/pkg/console"

func Color() {
	white := console.NewColor("#fff")
	console.Line(white("W"))
}
