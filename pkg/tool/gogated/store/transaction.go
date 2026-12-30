package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/manual_transaction"
)

func transaction(x context.Context) *manual_transaction.Transaction {
	t, _ := x.Value(transactionKey{}).(*manual_transaction.Transaction)

	return t
}
