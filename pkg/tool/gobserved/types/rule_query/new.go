package rule_query

func New(
	kind string,
	name string,
	group string,
	state string,
) *Query {
	return &Query{Type: kind, Name: name, Group: group, State: state}
}
