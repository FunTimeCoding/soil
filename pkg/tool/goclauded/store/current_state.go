package store

import (
	"database/sql"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func currentState(
	d *gorm.DB,
	identifier uint,
) (constant.State, error) {
	var result string

	if e := d.Model(decision.Stub()).Where(
		"identifier = ?",
		identifier,
	).Select(constant.StateColumn).Row().Scan(&result); errors.Is(e, sql.ErrNoRows) {
		return "", not_found.New(constant.DecisionKind, identifier)
	} else if e != nil {
		return "", e
	}

	return constant.State(result), nil
}
