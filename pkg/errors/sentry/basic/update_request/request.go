package update_request

type Request struct {
	Status   string `json:"status,omitempty"`
	Assignee string `json:"assignedTo,omitempty"`
}
