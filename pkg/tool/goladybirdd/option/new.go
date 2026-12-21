package option

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func New() *Ladybird {
	result := &Ladybird{Headless: true, CleanDelay: constant.CleanDelay}
	result.Client = func(o *ladybird_option.Option) face.LadybirdClient {
		o.ProfilePath = result.ProfilePath
		o.Headless = result.Headless

		return ladybird.New(o)
	}

	return result
}
