package response

type Subscription struct {
	Root          string `json:"root"`
	Label         string `json:"label"`
	Channel       string `json:"channel"`
	LastEventTime string `json:"last_event_time"`
}
