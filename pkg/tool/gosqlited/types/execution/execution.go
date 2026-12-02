package execution

type Execution struct {
	Columns    []string `json:"columns"`
	Rows       [][]any  `json:"rows"`
	Truncated  bool     `json:"truncated"`
	Changed    int64    `json:"changed"`
	RolledBack bool     `json:"rolled_back"`
}
