package face

import (
	"context"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/event"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/face"
)

type ChromiumClient interface {
	AcquireTarget(identifier string) (context.Context, error)
	Activate(
		x context.Context,
		targetIdentifier string,
	)
	CloseTab(
		x context.Context,
		identifier string,
	) error
	Context() context.Context
	CreateTab(
		x context.Context,
		l string,
	) (string, error)
	MustHostTab(
		x context.Context,
		s string,
	) *tab.Tab
	MustTabs(x context.Context) []*tab.Tab
	Page(identifier string) ChromiumProtocolClient
	Run(
		x context.Context,
		steps ...chromedp.Action[chromedp.Void],
	) error
	RunContext(
		o context.Context,
		steps ...chromedp.Action[chromedp.Void],
	) error
	HostTab(
		x context.Context,
		s string,
	) (*tab.Tab, error)
	Tabs(x context.Context) ([]*tab.Tab, error)
	TargetContext(identifier string) (context.Context, error)
	TargetCount() int
	Targets(x context.Context) ([]*target.Info, error)
	Wake(
		x context.Context,
		identifier string,
	) error
	Watch(observe func(*event.Event)) error
	Address() string
	face.Reachable
	Close()
}
