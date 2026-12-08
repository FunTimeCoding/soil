package directory_tester

import "github.com/funtimecoding/soil/pkg/directory/constant"

func Attributes(account string) map[string][]string {
	return map[string][]string{
		constant.ClassAttribute:   {constant.PersonClass},
		constant.AccountAttribute: {account},
		constant.NameAttribute:    {account},
		constant.SurnameAttribute: {account},
	}
}
