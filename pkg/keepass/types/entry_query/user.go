package entry_query

func (q *Query) User(v string) *Query {
	q.selection.User = v

	return q
}
