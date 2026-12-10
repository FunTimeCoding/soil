package face

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/history"
	"github.com/funtimecoding/soil/pkg/browser/chromium/snapshot"
	"time"
)

type ChromiumProtocolClient interface {
	Body(x context.Context) (string, error)
	ClickNode(
		x context.Context,
		backendNodeIdentifier int64,
	) error
	ClickQuery(
		x context.Context,
		s string,
	) error
	ClickSearch(
		x context.Context,
		s string,
	) error
	ClickTrusted(
		x context.Context,
		s string,
	) error
	EnterText(
		x context.Context,
		s string,
		text string,
	) error
	Evaluate(
		x context.Context,
		expression string,
		result any,
	) error
	EvaluatePromise(
		x context.Context,
		expression string,
		result any,
	) error
	FillNode(
		x context.Context,
		backendNodeIdentifier int64,
		value string,
		direct bool,
	) error
	FindNode(
		x context.Context,
		s string,
		index int,
	) (*chromedp.Node, bool, error)
	HasNodes(
		x context.Context,
		s string,
	) (bool, error)
	History(x context.Context) (*history.Result, error)
	Location(x context.Context) (string, error)
	MustBody(x context.Context) string
	MustClickQuery(
		x context.Context,
		s string,
	)
	MustClickSearch(
		x context.Context,
		s string,
	)
	MustEnterText(
		x context.Context,
		s string,
		text string,
	)
	MustFindNode(
		x context.Context,
		s string,
		index int,
	) (*chromedp.Node, bool)
	MustHasNodes(
		x context.Context,
		s string,
	) bool
	MustOuter(
		x context.Context,
		s string,
	) string
	MustSave(
		x context.Context,
		locator string,
		filename string,
	)
	MustWaitVisible(
		x context.Context,
		s string,
	)
	Navigate(
		x context.Context,
		l string,
	) error
	NeedReload(
		x context.Context,
		locator string,
	) bool
	Outer(
		x context.Context,
		s string,
	) (string, error)
	Reload(x context.Context) error
	Resource(
		x context.Context,
		locator string,
	) ([]byte, error)
	ResumePage(x context.Context) error
	Save(
		x context.Context,
		locator string,
		path string,
	) error
	Screenshot(x context.Context) ([]byte, error)
	SetValue(
		x context.Context,
		s string,
		value string,
	) error
	Snapshot(x context.Context) ([]*snapshot.Node, error)
	WaitVisible(
		x context.Context,
		s string,
	) error
	WithTimeout(d time.Duration) ChromiumProtocolClient
}
