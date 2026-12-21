package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/capture"
	"github.com/funtimecoding/soil/pkg/browser/firefox/content"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
	"github.com/funtimecoding/soil/pkg/browser/firefox/element"
	"github.com/funtimecoding/soil/pkg/browser/firefox/evaluation"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
	"net/http"
)

type FirefoxClient interface {
	http.Handler
	Tabs(x context.Context) ([]*tab.Tab, error)
	CreateTab(x context.Context, l string) (*tab.Tab, error)
	ReadTab(
		x context.Context,
		identifier int,
		raw bool,
	) (*content.Content, error)
	CloseTab(x context.Context, identifier int) error
	Navigate(
		x context.Context,
		identifier int,
		l string,
	) error
	NavigateBack(x context.Context, identifier int) error
	GroupTabs(
		x context.Context,
		tabIdentifiers []int,
		groupIdentifier int,
		title string,
		color string,
	) (int, error)
	UngroupTab(x context.Context, identifier int) error
	UpdateGroup(
		x context.Context,
		groupIdentifier int,
		title string,
		color string,
		collapsed *bool,
	) error
	AwaitLoad(
		x context.Context,
		identifier int,
		selector string,
		timeout int,
	) (*tab.Tab, error)
	Evaluate(
		x context.Context,
		identifier int,
		expression string,
	) (*evaluation.Evaluation, error)
	Click(
		x context.Context,
		identifier int,
		selector string,
	) (*element.Element, error)
	Fill(
		x context.Context,
		identifier int,
		selector string,
		value string,
		direct bool,
	) (*element.Element, error)
	Screenshot(x context.Context, identifier int) (*capture.Capture, error)
	DownloadFile(
		x context.Context,
		l string,
		path string,
	) (*download.Download, error)
	DownloadStatus(x context.Context, identifier int) ([]*download.Download, error)
	Close()
}
