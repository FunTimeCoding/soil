package render_change

type Change struct {
	State   string   `json:"state"`
	Minions []string `json:"minions"`
}
