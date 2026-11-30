package page_request

type Request struct {
	Kind    string `json:"kind"`
	Offer   int    `json:"offer"`
	Trusted bool   `json:"trusted"`
}
