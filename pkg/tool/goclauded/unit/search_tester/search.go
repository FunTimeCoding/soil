package search_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/conversation"
	"testing"
)

func Search(
	t *testing.T,
	x *search_index.Index,
	query string,
	kinds ...string,
) []*conversation.Conversation {
	t.Helper()
	result, e := x.Search(t.Context(), query, kinds, 20)
	assert.NoError(t, e)

	return result
}
