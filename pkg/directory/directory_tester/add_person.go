package directory_tester

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func addPerson(
	x context.Context,
	c *directory.Client,
	account string,
	name string,
) {
	add(
		x,
		c,
		directory.UserName(c.Base(), account),
		map[string][]string{
			constant.ClassAttribute:   {constant.PersonClass},
			constant.AccountAttribute: {account},
			constant.NameAttribute:    {name},
			constant.SurnameAttribute: {"Person"},
			constant.MailAttribute: {
				fmt.Sprintf("%s@example.test", account),
			},
			constant.PasswordAttribute: {fmt.Sprintf("%spassword", account)},
		},
	)
}
