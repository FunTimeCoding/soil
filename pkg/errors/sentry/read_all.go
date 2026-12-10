package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"net/url"
)

func readAll[T any](
	x context.Context,
	b *basic.Client,
	path string,
	query url.Values,
) ([]T, error) {
	var result []T
	var cursor string

	for {
		p, e := readPage[T](x, b, path, query, cursor)

		if e != nil {
			return nil, e
		}

		result = append(result, p.Items...)

		if p.Next == "" {
			return result, nil
		}

		if p.Next == cursor {
			return nil, unexpected.Format(
				"sentry %s: cursor did not advance: %s",
				path,
				cursor,
			)
		}

		cursor = p.Next
	}
}
