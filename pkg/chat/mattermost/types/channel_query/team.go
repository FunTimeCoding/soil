package channel_query

import "github.com/mattermost/mattermost/server/public/model"

func (q *Query) Team(t *model.Team) *Query {
	q.selection.Team = t

	return q
}
