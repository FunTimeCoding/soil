package update_machine

type Machine struct {
	Identifier  int    `json:"identifier"`
	Node        string `json:"node"`
	Name        string `json:"name"`
	Tags        string `json:"tags"`
	AutoStart   *bool  `json:"auto_start"`
	Cores       int    `json:"cores"`
	Memory      int    `json:"memory"`
	Description string `json:"description"`
	Delete      string `json:"delete"`
}
