package session

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/pricing"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_detail"
)

func (s *Service) SessionDetail(x context.Context, query string) (*session_detail.Detail, error) {
	r, e := s.store.ResolveSessionIdentifier(x, query)

	if e != nil {
		return nil, e
	}

	if !r.Found() {
		return nil, not_found.New(constant.SessionKind, query)
	}

	v, found, f := s.store.FindSession(x, r.Identifier())

	if f != nil {
		return nil, f
	}

	if !found {
		return nil, not_found.New(constant.SessionKind, query)
	}

	completions, f := s.store.SessionCompletions(x, v.Identifier)

	if f != nil {
		return nil, f
	}

	body, f := s.store.SessionSummary(x, v.Identifier)

	if f != nil {
		return nil, f
	}

	result := session_detail.New()
	result.Identifier = v.Identifier
	result.Slug = v.Slug
	result.Created = v.SessionTimestamp
	result.Session = v
	result.Alias = v.AliasValue()
	result.Description = v.Description
	result.TurnCount = v.TurnCount
	result.Completions = completions
	result.Summary = body

	if v.TokenUsage != "" {
		usage := map[string]*pricing.Tokens{}

		if json.Unmarshal([]byte(v.TokenUsage), &usage) == nil {
			result.Usage = usage

			for model, tokens := range usage {
				result.Cost += pricing.Cost(model, tokens)
			}
		}
	}

	return result, nil
}
