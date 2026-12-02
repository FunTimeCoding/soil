package execution

func New(
	columns []string,
	rows [][]any,
	truncated bool,
) *Execution {
	return &Execution{Columns: columns, Rows: rows, Truncated: truncated}
}
