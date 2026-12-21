package refusal

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/glebarez/go-sqlite"
	"modernc.org/sqlite/lib"
)

func Classify(e error) error {
	var f *sqlite.Error

	if !errors.As(e, &f) {
		return e
	}

	switch f.Code() & relationalConstant.LitePrimaryCodeMask {
	case sqlite3.SQLITE_ERROR:
		return validation.New("sqlite: %s", f.Error())
	case sqlite3.SQLITE_CONSTRAINT, sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED:
		return conflict.Format("sqlite: %s", f.Error())
	case sqlite3.SQLITE_READONLY:
		return forbidden.Format("sqlite: %s", f.Error())
	default:
		return e
	}
}
