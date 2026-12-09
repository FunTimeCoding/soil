package directory_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func Populate(
	x context.Context,
	c *directory.Client,
) {
	Bootstrap(x, c)
	addPerson(x, c, "member", "Member Person")
	addPerson(x, c, "outsider", "Outsider Person")
	add(
		x,
		c,
		directory.GroupName(c.Base(), "gate"),
		map[string][]string{
			constant.ClassAttribute:       {constant.GroupClass},
			constant.NameAttribute:        {"gate"},
			constant.GroupNumberAttribute: {"5000"},
			constant.MemberAttribute:      {"member"},
		},
	)
}
