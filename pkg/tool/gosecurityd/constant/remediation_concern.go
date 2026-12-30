package constant

import "time"

const (
	OverdueReboot        = "overdue_reboot"
	OverdueUpgrade       = "overdue_upgrade"
	OverdueRebootFormat  = "reboot %s"
	OverdueUpgradeFormat = "upgrade %s on %s"
)

var ConcernKinds = map[string]string{
	RemediationReboot:  OverdueReboot,
	RemediationUpgrade: OverdueUpgrade,
}

const (
	RemediationConcernAge    = 3 * 24 * time.Hour
	RemediationInterval      = 5 * time.Minute
	RemediationRetryInterval = 30 * time.Second
)

const (
	RemediationUnread        = "not read yet"
	RemediationTrackerUnread = "security tracker not loaded yet"
)
