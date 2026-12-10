package sentry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
	"net/url"
)

func readPage[T any](
	x context.Context,
	b *basic.Client,
	path string,
	query url.Values,
	cursor string,
) (*page.Page[T], error) {
	q := url.Values{}

	for k, v := range query {
		q[k] = append([]string{}, v...)
	}

	if cursor != "" {
		q.Set(constant.Cursor, cursor)
	}

	result := &page.Page[T]{}
	next, e := b.GetPage(x, path, q, &result.Items)

	if e != nil {
		return nil, e
	}

	result.Next = next

	return result, nil
}
