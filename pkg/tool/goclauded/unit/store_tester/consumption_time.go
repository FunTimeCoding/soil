package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ConsumptionTime(body string) string {
	o.t.Helper()
	var result string
	assert.FatalOnError(
		o.t,
		o.Store.Database().Raw(
			`SELECT COALESCE(CAST(consume_time AS TEXT), '') FROM queue
			WHERE body = ?`,
			body,
		).Scan(&result).Error,
	)

	return result
}
