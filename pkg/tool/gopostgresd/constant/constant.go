package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/identity/paragraph"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"time"
)

var Identity = identity.New(
	"gopostgresd",
	"Multi-instance PostgreSQL access bridge",
	"gopostgresd",
).WithInstructions(
	"PostgreSQL access.",
	paragraph.New(
		inventoryConstant.MultiInstance,
		inventoryConstant.MultiInstanceInstruction,
	),
)

const (
	Query         = "query"
	Explain       = "explain"
	ListSchemas   = "list_schemas"
	ListTables    = "list_tables"
	DescribeTable = "describe_table"
	ListIndexes   = "list_indexes"
	TableSizes    = "table_sizes"
)

const (
	DefaultSchema = "public"
	InstancePeer  = "postgres"
)

var BackupOperations = []string{
	"createBackup",
	"listBackups",
	"deleteBackup",
	"restoreBackup",
}

const (
	CreateBackup  = "create_backup"
	ListBackups   = "list_backups"
	RestoreBackup = "restore_backup"
	DeleteBackup  = "delete_backup"

	BackupParameter         = "backup"
	BackupDirectoryArgument = "backup-directory"
	BackupDirectoryUsage    = "Directory holding each instance's backups"
	BackupExtension         = ".dump"
	RestoreSuffix           = "_restore_"
	TableContentMarker      = " TABLE DATA "

	DumpProgram    = "pg_dump"
	RestoreProgram = "pg_restore"

	PasswordEnvironment        = "PGPASSWORD"
	ApplicationNameEnvironment = "PGAPPNAME"
	BackupDirectoryEnvironment = "BACKUP_DIRECTORY"
	ApplicationNameParameter   = "application_name"
	RestoreApplicationName     = "gopostgresd restore"

	DumpTimeout         = 30 * time.Minute
	RestoreTimeout      = 60 * time.Minute
	BackupWriteDeadline = RestoreTimeout + time.Minute

	DatabaseTaken      = "database %q exists and is not the instance's own"
	SessionsConnected  = "restore in place refused, other sessions are connected: %s"
	SessionDescription = "%s (%s@%s since %s)"
	UnnamedApplication = "(no application name)"
	BackupDeleted      = "backup %s of %s deleted"
	SizeUnreadable     = "database size of %s unreadable: %v"
)

const (
	RestoreBesideLabel    = "Restore beside"
	RestoreBesideConfirm  = "Restore %s from backup %s into a new database beside it? The live database is left alone."
	RestoreInPlaceLabel   = "Restore in place"
	RestoreInPlaceConfirm = "Restore %s from backup %s in place? This replaces the live database; it is refused while other sessions are connected."
)
