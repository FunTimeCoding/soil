package constant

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
