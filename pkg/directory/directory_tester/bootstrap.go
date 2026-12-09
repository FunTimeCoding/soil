package directory_tester

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func Bootstrap(
	x context.Context,
	c *directory.Client,
) {
	add(
		x,
		c,
		c.Base(),
		map[string][]string{
			constant.ClassAttribute: {"dcObject", "organization"},
			"dc":                    {"example"},
			"o":                     {"example"},
		},
	)
	add(
		x,
		c,
		fmt.Sprintf("%s,%s", constant.UserContainer, c.Base()),
		map[string][]string{
			constant.ClassAttribute: {"organizationalUnit"},
			"ou":                    {"people"},
		},
	)
	add(
		x,
		c,
		fmt.Sprintf("%s,%s", constant.GroupContainer, c.Base()),
		map[string][]string{
			constant.ClassAttribute: {"organizationalUnit"},
			"ou":                    {"groups"},
		},
	)
}
