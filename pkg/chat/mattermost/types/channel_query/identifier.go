package channel_query

import "github.com/funtimecoding/soil/pkg/chat/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection.Criterion = constant.MattermostChannelIdentifierCriterion
	q.selection.Identifier = v
	q.selection.Name = ""

	return q
}
