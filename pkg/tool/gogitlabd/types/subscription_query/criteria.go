package subscription_query

func (q *Query) Criteria() *Selection {
	result := q.selection

	return &result
}
