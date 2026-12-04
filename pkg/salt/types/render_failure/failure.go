package render_failure

type Failure struct {
	State   string   `json:"state"`
	Minions []string `json:"minions"`
}
