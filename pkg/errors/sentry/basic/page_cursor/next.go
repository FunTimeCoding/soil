package page_cursor

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"net/url"
)

func Next(header string) (string, error) {
	if header == "" {
		return "", unexpected.Format("sentry page: no Link header")
	}

	for _, s := range split(header) {
		e := parse(s)

		if e.parameters[constant.LinkRelation] != constant.RelationNext {
			continue
		}

		if e.parameters[constant.LinkResults] != constant.ResultsMore {
			return "", nil
		}

		l, f := url.Parse(e.target)

		if f != nil {
			return "", unexpected.Format(
				"sentry page: next link %q: %s",
				e.target,
				f,
			)
		}

		result := l.Query().Get(constant.Cursor)

		if result == "" {
			return "", unexpected.Format(
				"sentry page: next link %q carries no cursor",
				e.target,
			)
		}

		return result, nil
	}

	return "", unexpected.Format("sentry page: no next link in %q", header)
}
