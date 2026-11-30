package response

type RequestEvent struct {
	Context   string         `json:"context"`
	IsBlocked bool           `json:"isBlocked"`
	Request   *RequestDetail `json:"request"`
}
