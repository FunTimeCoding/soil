package refusal

import "maps"

func (t *Table) Override(
	status int,
	class string,
) *Table {
	result := &Table{rows: maps.Clone(t.rows)}
	result.rows[status] = class

	return result
}
