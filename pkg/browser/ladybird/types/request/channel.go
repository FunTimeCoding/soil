package request

type Channel struct {
	Type  string        `json:"type"`
	Value *ChannelValue `json:"value"`
}
