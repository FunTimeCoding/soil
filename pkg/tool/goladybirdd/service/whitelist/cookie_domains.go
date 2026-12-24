package whitelist

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func cookieDomains(x context.Context, d *sql.DB) ([]string, error) {
	r, e := d.QueryContext(x, constant.CookieDomainsQuery)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(r)
	var result []string

	for r.Next() {
		var v string

		if f := r.Scan(&v); f != nil {
			return nil, f
		}

		result = append(result, v)
	}

	return result, r.Err()
}
