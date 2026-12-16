package constant

import "time"

const (
	BackupKeepArgument = "backup-keep"
	BackupKeepUsage    = "Age past which a backup is pruned, after each new one and once a day; 0 keeps every backup"
	BackupKeepDefault  = 7 * 24 * time.Hour
	PruneInterval      = 24 * time.Hour
)

const (
	BackupKind           = "backup"
	BackupNameLayout     = "2006-01-02T15-04-05"
	ChecksumExtension    = ".sha256"
	ChecksumLine         = "%s  %s\n"
	BackupDirectoryMode  = 0o750
	BackupFileMode       = 0o640
	BackupNameRefused    = "backup name %q is not a %s timestamp"
	BackupDirectoryUnset = "backup directory is not configured"
	ChecksumMismatch     = "backup does not match its checksum: %s"
)
