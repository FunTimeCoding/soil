package gocertificate

type Listing struct {
	Authorities []*AuthoritySummary `json:"authorities"`
	Requests    []*RequestSummary   `json:"requests"`
}
