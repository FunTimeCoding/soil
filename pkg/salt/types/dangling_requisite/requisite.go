package dangling_requisite

type Requisite struct {
	State  string `json:"state"`
	Owner  string `json:"owner"`
	Module string `json:"module"`
	Target string `json:"target"`
	Line   int    `json:"line"`
}
