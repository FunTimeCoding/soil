package request

import "github.com/funtimecoding/soil/pkg/browser/constant"

func NewChannel(name string) *Channel {
	return &Channel{
		Type:  constant.LadybirdChannelValue,
		Value: NewChannelValue(name),
	}
}
