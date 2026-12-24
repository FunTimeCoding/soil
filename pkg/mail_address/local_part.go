package mail_address

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func LocalPart(address string) string {
	result, _, _ := strings.Cut(address, stringsConstant.Arobase)

	return result
}
