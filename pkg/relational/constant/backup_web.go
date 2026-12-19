package constant

const (
	BackupsTitle      = "Backups"
	BackupsPath       = "/"
	BackupsPattern    = "/{$}"
	BackupOpenPath    = "/backups/open"
	BackupShutPath    = "/backups/shut"
	BackupCreatePath  = "/backups/create"
	BackupDeletePath  = "/backups/delete"
	BackupRestorePath = "/backups/restore"
	BackupsMark       = "backups"
	BackupRowPrefix   = "backup-"
	InstanceField     = "instance"
	BackupField       = "backup"
	TargetField       = "target"
	BackupColumns     = 4
	BackupsNone       = "none"
	BackupsEmpty      = "No backups yet."
	InstancesEmpty    = "No instances configured."
	InstanceUnreached = "not reachable"
	InstanceFailing   = "failing"
	BackupNowLabel    = "Back up now"
	BackupDeleteLabel = "Delete"
	BackupDeleteAsk   = "Delete backup %s of %s?"
	BackupCreated     = "Backed up %s: %s, %s"
	BackupRemoved     = "Deleted backup %s of %s"
	BackupRestored    = "Restored %s from %s into %s"
	BackupCountOne    = "1 backup"
	BackupCountMany   = "%d backups"
	BackupCountNone   = "no backups"
)

const (
	RestoreBeside  = "beside"
	RestoreReplace = "in_place"
	TargetRefused  = "restore target %q is not offered"
)
