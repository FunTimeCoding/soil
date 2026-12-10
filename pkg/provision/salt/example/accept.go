package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/provision/salt"
)

func Accept() {
	c := salt.NewEnvironment()
	defer c.Close()
	result, e := c.AcceptKey(context.Background(), "test-minion")

	if e != nil {
		console.Format("accept error: %v\n", e)

		return
	}

	console.Format("accepted: %v\n", result)
}
