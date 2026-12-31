package constant

const (
	TimeMachine               = "tmutil"
	TimeMachineStatus         = "status"
	TimeMachineSnapshotList   = "listlocalsnapshotdates"
	TimeMachineSnapshotDelete = "deletelocalsnapshots"

	TimeMachineSettings = "/Library/Preferences/com.apple.TimeMachine"
	TimeMachineActive   = "1"

	Defaults     = "defaults"
	DefaultsRead = "read"
)

const (
	SnapshotLayout           = "2006-01-02-150405"
	SnapshotPattern          = `(?m)^\d{4}-\d{2}-\d{2}-\d{6}$`
	SnapshotReferenceLayout  = "2006-01-02 15:04:05 -0700"
	SnapshotReferencePattern = `ReferenceLocalSnapshotDate = "([^"]+)"`
	BackupActivePattern      = `(?m)^\s*Running = (\d);`
)
