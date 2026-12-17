package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/mock_client"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"testing"
)

func TestBoardQueryReadsByIdentifierAndExactName(t *testing.T) {
	m := mock_client.New()
	m.SeedBoard(7, "Alfa")
	m.SeedBoard(8, "Alfa Bravo")
	identified, e := m.Board(t.Context(), board_query.New().Identifier(7))
	assert.FatalOnError(t, e)
	assert.String(t, "Alfa", identified.Name)
	named, f := m.Board(t.Context(), board_query.New().Name("Alfa"))
	assert.FatalOnError(t, f)
	assert.Integer(t, 7, named.ID)
}

func TestBoardQuerySharedNameIsAmbiguous(t *testing.T) {
	m := mock_client.New()
	m.SeedBoard(7, "Alfa")
	m.SeedBoard(9, "Alfa")
	_, e := m.Board(t.Context(), board_query.New().Name("Alfa"))
	assert.True(t, ambiguous.Is(e))
}

func TestBoardQueryUnknownNameIsNotFound(t *testing.T) {
	_, e := mock_client.New().Board(
		t.Context(),
		board_query.New().Name("Nowhere"),
	)
	assert.True(t, not_found.Is(e))
}

func TestBoardQueryWithoutCriterionIsRefused(t *testing.T) {
	_, e := mock_client.New().Board(t.Context(), board_query.New())
	assert.True(t, validation.Is(e))
}
