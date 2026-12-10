package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
)

type JiraBoardClient interface {
	Board(
		x context.Context,
		identifier int,
	) (*jira.Board, error)
	BoardByName(
		x context.Context,
		name string,
	) (*jira.Board, error)
	MustBoardByName(
		x context.Context,
		name string,
	) *jira.Board
	BoardConfiguration(
		x context.Context,
		identifier int,
	) (*jira.BoardConfiguration, error)
	BoardLimits(
		x context.Context,
		identifier int,
	) ([]*board_limit.Limit, error)
	MustBoardLimits(
		x context.Context,
		identifier int,
	) []*board_limit.Limit
	Boards(x context.Context) ([]*jira.Board, error)
	MustBoards(x context.Context) []*jira.Board
	BoardSprints(
		x context.Context,
		identifier int,
	) ([]*jira.Sprint, error)
	MustBoardSprints(
		x context.Context,
		identifier int,
	) []*jira.Sprint
}
