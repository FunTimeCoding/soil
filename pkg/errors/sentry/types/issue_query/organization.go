package issue_query

func (q *Query) Organization(v string) *Query {
	q.selection.Organization = v

	return q
}
