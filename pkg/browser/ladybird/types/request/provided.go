package request

type Provided struct {
	Request      string    `json:"request"`
	StatusCode   int       `json:"statusCode"`
	ReasonPhrase string    `json:"reasonPhrase"`
	Headers      []*Header `json:"headers"`
	Body         *Text     `json:"body"`
}
