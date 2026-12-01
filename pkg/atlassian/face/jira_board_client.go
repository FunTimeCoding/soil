package face

import (
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
)

type JiraBoardClient interface {
	Board(identifier int) (*jira.Board, error)
	BoardByName(name string) (*jira.Board, error)
	MustBoardByName(name string) *jira.Board
	BoardConfiguration(identifier int) (*jira.BoardConfiguration, error)
	BoardLimits(identifier int) ([]*board_limit.Limit, error)
	MustBoardLimits(identifier int) []*board_limit.Limit
	Boards() ([]*jira.Board, error)
	MustBoards() []*jira.Board
	BoardSprints(identifier int) ([]*jira.Sprint, error)
	MustBoardSprints(identifier int) []*jira.Sprint
}
