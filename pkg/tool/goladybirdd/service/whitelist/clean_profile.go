package whitelist

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (s *Service) CleanProfile(x context.Context) (int64, error) {
	entries, e := s.store.Entries(x)

	if e != nil {
		return 0, e
	}

	d, found, f := s.openProfile(x)

	if f != nil || !found {
		return 0, f
	}

	defer errors.LogClose(d)
	domains, f := cookieDomains(x, d)

	if f != nil {
		return 0, f
	}

	var result int64

	for _, v := range domains {
		if keepingEntry(entries, v) != "" {
			continue
		}

		r, g := d.ExecContext(x, constant.CookieDeleteQuery, v)

		if g != nil {
			return result, g
		}

		n, h := r.RowsAffected()

		if h != nil {
			return result, h
		}

		result += n
	}

	return result, nil
}
