package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/identity/paragraph"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"time"
)

var Identity = identity.New(
	"gosqlited",
	"Multi-instance SQLite access bridge",
	"gosqlited",
).WithInstructions(
	"SQLite access to local daemon stores.",
	paragraph.New(
		inventoryConstant.MultiInstance,
		inventoryConstant.MultiInstanceInstruction,
	),
)

const (
	ListTables    = "list_tables"
	DescribeTable = "describe_table"
	ListIndexes   = "list_indexes"
	TableSizes    = "table_sizes"
	Query         = "query"
	Explain       = "explain"
)

const (
	CreateBackup  = "create_backup"
	ListBackups   = "list_backups"
	RestoreBackup = "restore_backup"
	DeleteBackup  = "delete_backup"
)

var BackupOperations = []string{
	"createBackup",
	"listBackups",
	"deleteBackup",
	"restoreBackup",
}

const (
	BackupParameter            = "backup"
	BackupDirectoryArgument    = "backup-directory"
	BackupDirectoryUsage       = "Directory holding each instance's backups"
	BackupDirectoryEnvironment = "BACKUP_DIRECTORY"
	BackupSubdirectory         = "backup"
	BackupExtension            = ".sqlite"
	RestoringExtension         = ".restoring"
	WalSuffix                  = "-wal"
	SharedMemorySuffix         = "-shm"
	BackupWriteDeadline        = 30 * time.Minute
	SnapshotStatement          = "VACUUM INTO ?"
	IntegrityCheckQuery        = "PRAGMA integrity_check"
	IntegrityOkay              = "ok"
	TableCountQuery            = "SELECT count(*) FROM sqlite_schema WHERE type = 'table'"
	JournalModeQuery           = "PRAGMA journal_mode"
	JournalModeWal             = "wal"
	JournalWalStatement        = "PRAGMA journal_mode = WAL"
	HoldersRefused             = "restore refused, the store is held open by %s"
	HolderDescription          = "%d %s"
	IntegrityRefused           = "backup %s failed its integrity check: %s"
	BackupDeleted              = "backup %s of %s deleted"
)

const (
	RestoreLabel   = "Restore"
	RestoreConfirm = "Restore %s from backup %s? This replaces the store; it is refused while any process holds it open."
)

const (
	HolderProgram       = "lsof"
	HolderFields        = "-Fpc"
	HolderPathSeparator = "--"
	HolderProcessField  = 'p'
	HolderCommandField  = 'c'
	HolderNoneExit      = 1
)

const (
	SqlParameter      = "sql"
	RowLimit          = 1000
	ExplainPrefix     = "EXPLAIN QUERY PLAN"
	TotalChangesQuery = "SELECT total_changes()"
	RollbackStatement = "ROLLBACK"
)

const (
	TableParameter       = "table"
	IdentifierQuote      = `"`
	IdentifierQuoteTwice = `""`
)
