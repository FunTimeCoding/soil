package whitelist

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func cookieDomains(d *sql.DB) ([]string, error) {
	r, e := d.Query(constant.CookieDomainsQuery)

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
