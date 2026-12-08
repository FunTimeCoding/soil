package constant

const (
	PostgresMessage    = "database: postgres"
	MaxOpenConnections = 10
	MaxIdleConnections = 5

	LitePathEnvironment = "LITE_PATH"
	LitePathUsage       = "SQLite database path"

	LiteMemory = ":memory:"
	DropColumn = "ALTER TABLE ? DROP COLUMN ?"

	LiteMessage = "database: sqlite"

	LiteDriverName  = "sqlite"
	LiteDialectName = "sqlite"

	LiteFileParameters           = "?_txlock=immediate&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	LiteMemoryParameters         = "?_pragma=foreign_keys(1)"
	LiteForeignParameters        = "mode=rw&_pragma=busy_timeout(5000)"
	LiteForeignCheckedParameters = "mode=rw&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	LiteForeignReadingParameters = "mode=ro&_pragma=busy_timeout(5000)"
	LiteFileScheme               = "file"

	LitePrimaryCodeMask = 0xff

	LiteUniversalTable = "lite_universal_time"

	PostgresAdministratorLocatorEnvironment = "POSTGRES_ADMINISTRATOR_LOCATOR"

	PostgresLocatorEnvironment = "POSTGRES_LOCATOR"
	PostgresLocatorUsage       = "Postgres locator"

	PostgresCommand         = "psql"
	PostgresUserArgument    = "--username"
	PostgresCommandArgument = "--command"
	PostgresFileArgument    = "--file"
	PostgresEchoAllFlag     = "--echo-all"

	PostgresDumpCommand = "pg_dump"

	PostgresDialectName = "postgres"
)
