package lite

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/glebarez/go-sqlite"
	"modernc.org/sqlite/lib"
)

func IsBusy(e error) bool {
	if f, okay := errors.AsType[*sqlite.Error](e); okay {
		return f.Code()&constant.LitePrimaryCodeMask == sqlite3.SQLITE_BUSY
	}

	return false
}
