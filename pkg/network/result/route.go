package result

type Route struct {
	Destination string `json:"destination"`
	Address     string `json:"address"`
	Source      string `json:"source"`
	Interface   string `json:"interface"`
	Gateway     string `json:"gateway,omitempty"`
	Failure     string `json:"failure,omitempty"`
}
