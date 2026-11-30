package request

func NewChannelValue(name string) *ChannelValue {
	return &ChannelValue{Channel: name}
}
