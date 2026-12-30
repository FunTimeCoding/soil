package manual_transaction

import "github.com/funtimecoding/soil/pkg/relational"

func (t *Transaction) Rollback() error {
	return relational.EndError(t.database, t.database.Rollback().Error)
}
