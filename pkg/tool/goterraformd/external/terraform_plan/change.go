package terraform_plan

type Change struct {
	Actions []string       `json:"actions"`
	Old     map[string]any `json:"before"`
	New     map[string]any `json:"after"`
}
