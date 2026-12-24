package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/dispatch_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
	"time"
)

func TestWatcherDispatchReplyInWatchedThread(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:       "reply",
				RootId:   "alfa",
				UserId:   "foxtrot",
				Message:  "first message",
				CreateAt: dispatch_tester.PostTime().UnixMilli(),
			},
		),
	)
	events := o.Watcher.Drain()["alfa"]
	assert.Count(t, 1, events)
	assert.String(t, "Foxtrot", events[0].Author)
	assert.String(t, "message", events[0].Noun)
	assert.String(t, "Foxtrot: first message", events[0].Line)
	assert.True(t, events[0].Time.Equal(dispatch_tester.PostTime()))
}

func TestWatcherDispatchIgnoresUnwatchedThread(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:      "reply",
				RootId:  "other",
				UserId:  "foxtrot",
				Message: "not ours",
			},
		),
	)
	assert.Count(t, 0, o.Watcher.Drain())
}

func TestWatcherDispatchIgnoresOwnPost(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:      "reply",
				RootId:  "alfa",
				UserId:  "selfuser",
				Message: "posted by the daemon",
			},
		),
	)
	assert.Count(t, 0, o.Watcher.Drain())
}

func TestWatcherDispatchReactionResolvesThroughIndex(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddReply("alfa", "hotel")
	o.Client.AddUser("golf", "Golf")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.ReactionEvent(
			model.WebsocketEventReactionAdded,
			&model.Reaction{
				UserId:    "golf",
				PostId:    "hotel",
				EmojiName: "eyes",
			},
		),
	)
	events := o.Watcher.Drain()["alfa"]
	assert.Count(t, 1, events)
	assert.String(t, "reaction", events[0].Noun)
	assert.String(t, "Golf", events[0].Author)
	assert.String(t, "Golf reacted :eyes:", events[0].Line)
}

func TestWatcherDispatchFlattensMessageLine(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:      "reply",
				RootId:  "alfa",
				UserId:  "foxtrot",
				Message: "one\n  two\n\nthree",
			},
		),
	)
	events := o.Watcher.Drain()["alfa"]
	assert.Count(t, 1, events)
	assert.String(t, "Foxtrot: one two three", events[0].Line)
}

func TestWatcherDispatchRemovedReactionLine(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddReply("alfa", "hotel")
	o.Client.AddUser("golf", "Golf")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.ReactionEvent(
			model.WebsocketEventReactionRemoved,
			&model.Reaction{
				UserId:    "golf",
				PostId:    "hotel",
				EmojiName: "eyes",
			},
		),
	)
	events := o.Watcher.Drain()["alfa"]
	assert.Count(t, 1, events)
	assert.String(t, "reaction", events[0].Noun)
	assert.String(t, "Golf removed :eyes:", events[0].Line)
}

func TestWatcherDispatchReactionOnUnknownPostIgnored(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("golf", "Golf")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.ReactionEvent(
			model.WebsocketEventReactionAdded,
			&model.Reaction{
				UserId:    "golf",
				PostId:    "elsewhere",
				EmojiName: "eyes",
			},
		),
	)
	assert.Count(t, 0, o.Watcher.Drain())
}

func TestWatcherForgetStopsMatching(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Forget("alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:      "reply",
				RootId:  "alfa",
				UserId:  "foxtrot",
				Message: "after unsubscribe",
			},
		),
	)
	assert.Count(t, 0, o.Watcher.Drain())
}

func TestWatcherDueHoldsRootInsideItsWindow(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Watcher.Index(t.Context(), "alfa")
	o.Watcher.Dispatch(
		t.Context(),
		worker_tester.PostEvent(
			&model.Post{
				Id:      "reply",
				RootId:  "alfa",
				UserId:  "foxtrot",
				Message: "first message",
			},
		),
	)
	assert.Count(t, 0, o.Watcher.Due(time.Now(), constant.DebounceWindow))
	assert.Count(
		t,
		1,
		o.Watcher.Due(
			time.Now().Add(2*constant.DebounceWindow),
			constant.DebounceWindow,
		),
	)
	assert.Count(t, 0, o.Watcher.Drain())
}

func TestWatcherDueCoalescesRootsEvents(t *testing.T) {
	o := worker_tester.New(t).DispatchWatcher()
	o.Client.AddPost("alfa")
	o.Client.AddUser("foxtrot", "Foxtrot")
	o.Watcher.Index(t.Context(), "alfa")

	for _, m := range []string{"first", "second", "third"} {
		o.Watcher.Dispatch(
			t.Context(),
			worker_tester.PostEvent(
				&model.Post{
					Id:      m,
					RootId:  "alfa",
					UserId:  "foxtrot",
					Message: m,
				},
			),
		)
	}

	due := o.Watcher.Due(
		time.Now().Add(2*constant.DebounceWindow),
		constant.DebounceWindow,
	)
	assert.Count(t, 1, due)
	var texts []string

	for _, e := range due["alfa"] {
		texts = append(texts, e.Line)
	}

	assert.Strings(
		t,
		[]string{"Foxtrot: first", "Foxtrot: second", "Foxtrot: third"},
		texts,
	)
	assert.Count(t, 0, o.Watcher.Drain())
}
