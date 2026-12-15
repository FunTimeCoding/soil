package prometheus

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/parse_answer"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (c *Client) Selectors(
	x context.Context,
	query string,
) ([]*selector.Selector, error) {
	u := c.raw.URL(constant.ParseQueryPath, nil)
	v := u.Query()
	v.Set(webConstant.ParameterQuery, query)
	u.RawQuery = v.Encode()
	r, e := http.NewRequestWithContext(x, http.MethodGet, u.String(), nil)

	if e != nil {
		return nil, fmt.Errorf("parse query request: %w", e)
	}

	_, body, f := c.raw.Do(x, r)

	if f != nil {
		return nil, f
	}

	var answer parse_answer.ParseAnswer

	if g := notation.DecodeBytes(body, &answer); g != nil {
		return nil, fmt.Errorf("parse query answer: %w", g)
	}

	return treeSelectors(answer.Tree, nil), nil
}
