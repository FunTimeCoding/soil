package face

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/face"
)

type LadybirdClient interface {
	face.Reachable
	Address() string
	Tree(x context.Context) ([]*response.Context, error)
	Navigate(
		x context.Context,
		context string,
		locator string,
	) error
	Evaluate(
		x context.Context,
		context string,
		expression string,
	) (json.RawMessage, error)
	CallFunction(
		x context.Context,
		context string,
		declaration string,
		arguments ...any,
	) (json.RawMessage, error)
	Type(
		x context.Context,
		context string,
		text string,
	) error
	AddPreloadScript(
		x context.Context,
		declaration string,
		channel string,
	) error
	CreateTab(
		x context.Context,
		background bool,
	) (string, error)
	CloseTab(
		x context.Context,
		context string,
	) error
	AddIntercept(
		x context.Context,
		context string,
	) (string, error)
	RemoveIntercept(
		x context.Context,
		intercept string,
	) error
	ProvideBlank(
		x context.Context,
		identifier string,
	) error
	DeleteCookies(
		x context.Context,
		context string,
	) error
	Screenshot(
		x context.Context,
		context string,
	) ([]byte, error)
	Subscribe(
		x context.Context,
		events ...string,
	) error
	Start(x context.Context)
	Close()
}
