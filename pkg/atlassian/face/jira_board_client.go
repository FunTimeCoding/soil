package face

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
)

type JiraBoardClient interface {
	Board(
		x context.Context,
		q *board_query.Query,
	) (*jira.Board, error)
	MustBoard(
		x context.Context,
		q *board_query.Query,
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
