package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/n8n"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

// Reference: https://docs.n8n.io/api/api-reference/
func main() {
	interrupt.Run(
		func(x context.Context) {
			c := n8n.NewEnvironment()
			defer c.Close()

			for _, w := range c.Workflows(x) {
				console.Format("Workflow: %s\n", w.Name)

				for _, n := range w.Nodes {
					console.Format("  Node: %s\n", n.Name)

					for k, v := range n.Credentials {
						console.Format("    Credential: %s = %s\n", k, v)
					}
				}
			}
		},
	)
}
