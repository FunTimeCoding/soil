package response

func NewSubscription(
	root string,
	label string,
	channel string,
	lastEventTime string,
) *Subscription {
	return &Subscription{
		Root:          root,
		Label:         label,
		Channel:       channel,
		LastEventTime: lastEventTime,
	}
}
