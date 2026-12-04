package silent_edge

type Edge struct {
	State   string `json:"state"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Line    int    `json:"line"`
	Minions int    `json:"minions"`
}
