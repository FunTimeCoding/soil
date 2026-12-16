package argument

type UpdateIssue struct {
	Identifier string `json:"identifier"`
	Status     string `json:"status"`
	Assignee   string `json:"assignedTo"`
}
