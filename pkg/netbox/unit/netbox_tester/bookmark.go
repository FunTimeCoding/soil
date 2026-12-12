package netbox_tester

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func Bookmark() *netbox.Bookmark {
	return netbox.NewBookmark(
		"alfa",
		1,
		2132,
		constant.DeviceAddress,
		"https://host.example/api/extras/bookmarks/1/",
		*netbox.NewBriefUser(
			"bravo",
			1,
			"https://host.example/api/users/users/1/",
			"bravo",
		),
	)
}
