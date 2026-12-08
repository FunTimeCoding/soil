package directory

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func UserName(
	base string,
	account string,
) string {
	return fmt.Sprintf(
		"%s=%s,%s,%s",
		constant.AccountAttribute,
		account,
		constant.UserContainer,
		base,
	)
}
