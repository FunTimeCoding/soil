package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
)

func (w *Watcher) Index(
	x context.Context,
	root string,
) {
	w.remember(root, root)
	var replies []*post.Post
	e := w.guard.Attempt(
		x,
		func(y context.Context) error {
			p, f := w.client.FindPost(y, root)

			if f != nil {
				return f
			}

			replies, f = w.client.Thread(y, p)

			return f
		},
	)

	if e != nil {
		w.report(e)

		return
	}

	for _, v := range replies {
		w.remember(v.Identifier, root)
	}
}
