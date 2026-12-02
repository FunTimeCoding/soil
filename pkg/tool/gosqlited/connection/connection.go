package connection

import "database/sql"

type Connection struct {
	writing *sql.DB
	reading *sql.DB
}
