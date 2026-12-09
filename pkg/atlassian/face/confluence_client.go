package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/search_result"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
)

type ConfluenceClient interface {
	Reachable(x context.Context) error
	Favorites(x context.Context) ([]*page.Page, error)
	Watched(x context.Context) ([]*page.Page, error)
	Close()
	Page(
		x context.Context,
		identifier string,
	) (*page.Page, error)
	DraftPage(
		x context.Context,
		identifier string,
	) (*page.Page, error)
	DraftOverlay(
		x context.Context,
		identifier string,
	) (*page.Page, error)
	Search(
		x context.Context,
		query string,
		a ...any,
	) ([]*search_result.Result, error)
	Spaces(x context.Context) ([]*space.Space, error)
	ChildPagesByIdentifier(
		x context.Context,
		identifier string,
	) ([]*page.Page, error)
	CreatePage(
		x context.Context,
		spaceIdentifier string,
		parentIdentifier string,
		title string,
		markdown string,
	) (*page.Page, error)
	CreateDraftPage(
		x context.Context,
		spaceIdentifier string,
		parentIdentifier string,
		title string,
		markdown string,
	) (*page.Page, error)
	PutPage(
		x context.Context,
		identifier string,
		title string,
		body string,
		version int,
		message string,
		status string,
	) (*page.Page, error)
	UpdatePage(
		x context.Context,
		identifier string,
		title string,
		markdown string,
		message string,
	) (*page.Page, error)
	DraftPages(x context.Context) ([]*page.Page, error)
	SpacePages(
		x context.Context,
		identifier string,
		status string,
	) ([]*page.Page, error)
	AddComment(
		x context.Context,
		pageIdentifier string,
		body string,
	) error
	Delete(
		x context.Context,
		pageIdentifier string,
	) error
	DeleteDraft(
		x context.Context,
		pageIdentifier string,
	) error
}
