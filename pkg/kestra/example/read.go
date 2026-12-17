package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kestra"
)

func Read(x context.Context) {
	k := kestra.NewEnvironment()
	defer k.Close()

	if true {
		console.Line("Namespaces")

		for _, n := range k.Namespaces(x) {
			console.Format("Namespace: %+v\n", n)

			for _, f := range k.Flows(x, n) {
				console.Format("  Flow: %+v\n", f)
			}
		}
	}

	if false {
		console.Line("Users")

		for _, f := range k.Users(x) {
			console.Format("  %+v\n", f)
		}
	}
}
