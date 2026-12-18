package requester

import (
	"bytes"
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) build(
	x context.Context,
	q *request.Request,
) (*http.Request, error) {
	if q.Method == http.MethodGet && len(q.Body) > 0 {
		return nil, unexpected.Format(
			"GET with a %d-byte body: set the request's method",
			len(q.Body),
		)
	}

	target := q.Locator

	if target == "" {
		if r.base == nil {
			return nil, unexpected.Format("%s %s: no base", q.Method, q.Path)
		}

		target = r.base.Copy().Path(q.Path).String()
	}

	result, e := http.NewRequestWithContext(
		x,
		q.Method,
		target,
		bytes.NewReader(q.Body),
	)

	if e != nil {
		return nil, e
	}

	result.Close = q.Close

	if len(q.Parameters) > 0 {
		if result.URL.RawQuery == "" {
			result.URL.RawQuery = q.Parameters.Encode()
		} else {
			result.URL.RawQuery = join.Empty(
				result.URL.RawQuery,
				stringsConstant.Ampersand,
				q.Parameters.Encode(),
			)
		}
	}

	if q.ContentType != "" {
		result.Header.Set(constant.ContentTypeHeader, q.ContentType)
	}

	if !q.ConditionalTime.IsZero() {
		result.Header.Set(
			constant.ConditionalModifiedHeader,
			q.ConditionalTime.UTC().Format(http.TimeFormat),
		)
	}

	if r.userAgent != "" {
		result.Header.Set(constant.UserAgentHeader, r.userAgent)
	}

	for k, v := range r.header {
		result.Header.Set(k, v)
	}

	for k, v := range q.Header {
		result.Header.Set(k, v)
	}

	for _, c := range q.Cookies {
		result.AddCookie(c)
	}

	if r.authorizer != nil && result.URL.Host == r.ownHost() {
		if e = r.authorizer.Authorize(result); e != nil {
			return nil, e
		}
	}

	return result, nil
}
