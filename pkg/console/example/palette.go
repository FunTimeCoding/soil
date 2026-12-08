package example

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
)

func Palette() {
	for r := range 15 {
		for g := range 15 {
			for b := range 15 {
				console.Format(
					"%s",
					console.NewColor(fmt.Sprintf("#%x%x%x", r, g, b))("W"),
				)
			}

			console.Line()
		}
	}
}
