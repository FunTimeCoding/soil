package relational

import "github.com/funtimecoding/soil/pkg/errors"

func (d *Database) Timezone() string {
	var result string
	errors.Panic(d.QueryRow("SHOW TIMEZONE").Scan(&result))

	return result
}
