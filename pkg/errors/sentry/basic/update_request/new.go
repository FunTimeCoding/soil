package update_request

func New(
	status string,
	assignee string,
) *Request {
	return &Request{Status: status, AssignedTo: assignee}
}
