package search

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/block"
)

func (s *Service) ConversationBlocks(
	x context.Context,
	session string,
	kinds []string,
) ([]*block.Block, error) {
	return s.search.ConversationBlocks(x, session, kinds)
}
