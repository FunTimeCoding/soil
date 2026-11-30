package whitelist

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (s *Service) ProfileCookies() (map[string][]string, error) {
	result := map[string][]string{}
	d, found, e := s.openProfile()

	if e != nil || !found {
		return result, e
	}

	defer errors.LogClose(d)
	r, f := d.Query(constant.CookiePathsQuery)

	if f != nil {
		return nil, f
	}

	defer errors.LogClose(r)

	for r.Next() {
		var domain, path string

		if g := r.Scan(&domain, &path); g != nil {
			return nil, g
		}

		result[domain] = append(result[domain], path)
	}

	return result, r.Err()
}
