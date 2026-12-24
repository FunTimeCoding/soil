package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	goquerydConstant "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (s *Service) SearchRelevant(
	x context.Context,
	query string,
	limit int,
	exclude []string,
) ([]memory_record.SearchResult, error) {
	p := &client.GetSearchParams{
		Query:      query,
		Collection: new(constant.DefaultCollection),
		Limit:      &limit,
		Full:       new(true),
		Mode:       new(client.GetSearchParamsMode(goquerydConstant.HybridMode)),
	}

	if len(exclude) > 0 {
		p.Exclude = &exclude
	}

	var outcome *client.SearchOutcome

	if e := s.guard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			outcome, f = s.query.GetSearch(y, p)

			return f
		},
	); e != nil {
		return nil, e
	}
	var matches []memory_record.SearchResult

	for _, r := range outcome.Results {
		identifier, f := extractIdentifier(r.Path)

		if f != nil {
			continue
		}

		m, g := s.store.GetMemory(x, identifier)

		if g != nil {
			continue
		}

		matches = append(
			matches,
			memory_record.SearchResult{
				Identifier:  m.Identifier,
				Name:        m.Name,
				Content:     m.Content,
				Description: m.Description,
				Type:        m.Type,
				UpdateTime:  m.UpdateTime,
				Rank:        float64(r.Score),
				Tags:        m.Tags,
				Metadata:    m.Metadata,
			},
		)
	}

	return matches, nil
}
