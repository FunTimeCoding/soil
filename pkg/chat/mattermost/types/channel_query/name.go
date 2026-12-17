package channel_query

import "github.com/funtimecoding/soil/pkg/chat/constant"

func (q *Query) Name(v string) *Query {
	q.selection.Criterion = constant.MattermostChannelNameCriterion
	q.selection.Name = v
	q.selection.Identifier = ""

	return q
}
