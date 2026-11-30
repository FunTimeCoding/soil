package response

func NewRequestEvent() *RequestEvent {
	return &RequestEvent{Request: NewRequestDetail()}
}
