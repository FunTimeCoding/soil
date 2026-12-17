package board_query

func (q *Query) Criteria() *Selection {
	result := q.selection

	return &result
}
