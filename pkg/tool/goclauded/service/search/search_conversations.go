package search

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/conversation"
)

func (s *Service) SearchConversations(
	x context.Context,
	query string,
	kinds []string,
	limit int,
) ([]*conversation.Conversation, error) {
	if limit <= 0 {
		limit = constant.SearchConversationLimit
	}

	result, e := s.search.Search(
		x,
		query,
		kinds,
		min(limit, constant.SearchConversationMaximum),
	)

	if e != nil {
		return nil, e
	}

	for _, c := range result {
		c.Name = s.sessionName(x, c.Session)
	}

	return result, nil
}
