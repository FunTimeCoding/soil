package manual_transaction

import "github.com/funtimecoding/soil/pkg/relational"

func (t *Transaction) Commit() error {
	return relational.EndError(t.database, t.database.Commit().Error)
}
