package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

type LinkAceClient interface {
	Address() string
	Close()
	CreateLink(
		x context.Context,
		l string,
		title string,
		listIdentifier int,
		tags []string,
	) (*link.Link, error)
	CreateList(
		x context.Context,
		name string,
		description string,
	) (*list.List, error)
	CreateNote(
		x context.Context,
		linkIdentifier int,
		text string,
	) (*note.Note, error)
	CreateTag(
		x context.Context,
		name string,
	) (*tag.Tag, error)
	DeleteLink(
		x context.Context,
		identifier int,
	) error
	DeleteList(
		x context.Context,
		identifier int,
	) error
	DeleteNote(
		x context.Context,
		identifier int,
	) error
	DeleteTag(
		x context.Context,
		identifier int,
	) error
	Link(
		x context.Context,
		identifier int,
	) (*link.Link, error)
	ListLinks(
		x context.Context,
		identifier int,
	) ([]*link.Link, error)
	LinksByListPage(
		x context.Context,
		identifier int,
		p int,
	) (*page.Page[*link.Link], error)
	LinksPage(
		x context.Context,
		p int,
	) (*page.Page[*link.Link], error)
	List(
		x context.Context,
		name string,
	) (*list.List, error)
	Lists(x context.Context) ([]*list.List, error)
	ListsPage(
		x context.Context,
		p int,
	) (*page.Page[*list.List], error)
	NotesByLinkPage(
		x context.Context,
		linkIdentifier int,
		p int,
	) (*page.Page[*note.Note], error)
	Reachable(x context.Context) error
	Search(
		x context.Context,
		query string,
	) ([]*link.Link, error)
	SearchPage(
		x context.Context,
		query string,
		p int,
	) (*page.Page[*link.Link], error)
	Tag(
		x context.Context,
		name string,
	) (*tag.Tag, error)
	Tags(x context.Context) ([]*tag.Tag, error)
	TagsPage(
		x context.Context,
		p int,
	) (*page.Page[*tag.Tag], error)
	UpdateLink(
		x context.Context,
		identifier int,
		patch map[string]any,
	) (*link.Link, error)
	UpdateList(
		x context.Context,
		identifier int,
		patch map[string]any,
	) (*list.List, error)
	UpdateNote(
		x context.Context,
		identifier int,
		text string,
	) (*note.Note, error)
	UpdateTag(
		x context.Context,
		identifier int,
		patch map[string]any,
	) (*tag.Tag, error)
}
