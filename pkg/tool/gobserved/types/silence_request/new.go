package silence_request

func New(
	alert string,
	matchers string,
	comment string,
	duration string,
) *Request {
	return &Request{
		Alert:    alert,
		Matchers: matchers,
		Comment:  comment,
		Duration: duration,
	}
}
