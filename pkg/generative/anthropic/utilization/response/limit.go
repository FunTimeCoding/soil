package response

type Limit struct {
	Kind      string  `json:"kind"`
	Percent   int     `json:"percent"`
	ResetTime *string `json:"resets_at"`
	Scope     *Scope  `json:"scope"`
}
