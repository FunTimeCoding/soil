package alliance

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gw2"
)

func PrintAccount(c *gw2.Client) {
	console.Format("%+v", c.Account())
}
