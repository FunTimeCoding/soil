package document_projection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (p *Projection) listing(x context.Context) (map[string]*client.SearchResult, error) {
	result := map[string]*client.SearchResult{}
	limit := constant.ListPage

	for offset := 0; ; offset += limit {
		var page *client.ListOutcome

		if e := p.guard.Attempt(
			x,
			func(y context.Context) error {
				var f error
				page, f = p.query.GetList(
					y,
					&client.GetListParams{
						Collection: p.collection,
						Limit:      &limit,
						Offset:     &offset,
					},
				)

				return f
			},
		); e != nil {
			return nil, e
		}

		for i := range page.Results {
			result[page.Results[i].Path] = &page.Results[i]
		}

		if len(page.Results) < limit {
			return result, nil
		}
	}
}
