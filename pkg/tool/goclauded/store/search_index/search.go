package search_index

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/conversation"
	"strings"
)

func (i *Index) Search(
	x context.Context,
	query string,
	kinds []string,
	limit int,
) ([]*conversation.Conversation, error) {
	terms := strings.Fields(query)

	if len(terms) == 0 {
		return nil, nil
	}

	return i.matches(x, terms, kindsOrDefault(kinds), limit)
}
