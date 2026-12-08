package directory_tester

import (
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func Populate(c *directory.Client) {
	Bootstrap(c)
	addPerson(c, "member", "Member Person")
	addPerson(c, "outsider", "Outsider Person")
	add(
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
