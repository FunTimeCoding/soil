package response

type Message struct {
	Channel string       `json:"channel"`
	Value   *RemoteValue `json:"data"`
	Source  *Source      `json:"source"`
}
