package constant

const (
	ListTablesQuery = `
SELECT name AS table_name, type AS table_type
FROM sqlite_schema
WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%'
ORDER BY name`
	DescribeTableQuery = `
SELECT
    name AS column_name,
    type AS data_type,
    "notnull" AS not_null,
    dflt_value AS column_default,
    pk AS primary_key
FROM pragma_table_info(?)
ORDER BY cid`
	ListIndexesQuery = `
SELECT
    i.name AS index_name,
    i."unique" AS is_unique,
    i.origin AS origin,
    s.sql AS definition
FROM pragma_index_list(?) i
LEFT JOIN sqlite_schema s ON s.name = i.name
ORDER BY i.name`
	TableNamesQuery = `
SELECT name
FROM sqlite_schema
WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
ORDER BY name`
	TableBytesQuery = `
SELECT s.tbl_name, SUM(d.pgsize)
FROM dbstat d
JOIN sqlite_schema s ON s.name = d.name
WHERE s.type IN ('table', 'index')
GROUP BY s.tbl_name`
	RowCountQuery = "SELECT count(*) FROM %s"
)

var TableSizeColumns = []string{"table_name", "row_count", "total_bytes"}
