package request

import "github.com/funtimecoding/soil/pkg/browser/constant"

func NewTab(background bool) *Tab {
	return &Tab{Type: constant.LadybirdTabType, Background: background}
}
