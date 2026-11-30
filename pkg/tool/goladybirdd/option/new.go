package option

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func New() *Ladybird {
	result := &Ladybird{Headless: true, CleanDelay: constant.CleanDelay}
	result.Client = func(events func(*message.Reply)) face.LadybirdClient {
		o := ladybird_option.New()
		o.ProfilePath = result.ProfilePath
		o.Headless = result.Headless
		o.Event = events
		c := ladybird.New(o)
		c.Open()

		return c
	}

	return result
}
