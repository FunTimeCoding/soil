package intent

type Change struct {
	Name string `json:"name"`
	Node string `json:"node"`
	Old  string `json:"from"`
	New  string `json:"to"`
}
