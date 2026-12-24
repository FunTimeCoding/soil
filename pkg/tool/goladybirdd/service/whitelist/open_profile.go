package whitelist

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (s *Service) openProfile(x context.Context) (*sql.DB, bool, error) {
	if s.profileDatabase == "" || !system.FileExists(s.profileDatabase) {
		return nil, false, nil
	}

	d := connection.NewForeign(s.profileDatabase)
	var tables int

	if e := d.QueryRowContext(
		x,
		relationalConstant.LiteTableExistsQuery,
		constant.CookieTable,
	).Scan(&tables); e != nil || tables == 0 {
		errors.LogClose(d)

		return nil, false, e
	}

	return d, true, nil
}
