package ladybird_option

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

type Option struct {
	DriverPath  string
	Address     string
	ProfilePath string
	Headless    bool
	Event       func(*message.Reply)
	Events      []string
	Preloads    []*request.Preload
}
