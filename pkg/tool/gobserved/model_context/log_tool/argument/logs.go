package argument

type Logs struct {
	Query string  `json:"query"`
	Start string  `json:"start"`
	End   string  `json:"end"`
	Limit float64 `json:"limit"`
}
