package status

type Status struct {
	Name      string `json:"name"`
	Command   string `json:"command"`
	Running   bool   `json:"running"`
	StartTime string `json:"start_time,omitzero"`
}
