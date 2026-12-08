package directory_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func Bootstrap(c *directory.Client) {
	add(
		c,
		c.Base(),
		map[string][]string{
			constant.ClassAttribute: {"dcObject", "organization"},
			"dc":                    {"example"},
			"o":                     {"example"},
		},
	)
	add(
		c,
		fmt.Sprintf("%s,%s", constant.UserContainer, c.Base()),
		map[string][]string{
			constant.ClassAttribute: {"organizationalUnit"},
			"ou":                    {"people"},
		},
	)
	add(
		c,
		fmt.Sprintf("%s,%s", constant.GroupContainer, c.Base()),
		map[string][]string{
			constant.ClassAttribute: {"organizationalUnit"},
			"ou":                    {"groups"},
		},
	)
}
