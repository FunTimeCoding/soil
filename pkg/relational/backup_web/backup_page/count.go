package backup_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational/constant"
)

func count(n int) string {
	switch n {
	case 0:
		return constant.BackupCountNone
	case 1:
		return constant.BackupCountOne
	default:
		return fmt.Sprintf(constant.BackupCountMany, n)
	}
}
