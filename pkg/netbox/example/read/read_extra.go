package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readExtra(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustNotificationGroups(x) {
		console.Format("NotificationGroup: %s\n", g.Format(f))
	}

	for _, t := range n.MustTags(x) {
		console.Format("Tag: %s\n", t.Format(f))
	}

	for _, b := range n.MustBookmarks(x) {
		console.Format("Bookmark: %s\n", b.Format(f))
	}

	if false {
		for _, c := range n.MustConfigurationContexts(x) {
			console.Format("ConfigContext: %s\n", c.Format(f))
		}
	}

	for _, t := range n.MustConfigurationTemplates(x) {
		console.Format("ConfigTemplate: %s\n", t.Format(f))
	}
}
