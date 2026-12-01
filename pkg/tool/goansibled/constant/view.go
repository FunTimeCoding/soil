package constant

const (
	ViewWidth      = 80
	ViewStar       = "*"
	ViewStarLeast  = 3
	ViewPlay       = "PLAY [%s]"
	ViewTask       = "TASK [%s]"
	ViewNotified   = "RUNNING HANDLER [%s]"
	ViewDuration   = "%s (%.1fs)"
	ViewRecap      = "PLAY RECAP"
	ViewRecapHost  = "%-26s : %s"
	ViewRecapCount = "%s=%-4d"
	ViewHost       = "%s: [%s]"
	ViewItem       = "%s: [%s] => (item=%s)"
	ViewResult     = "%s => %s"
	ViewFailed     = "fatal: [%s]: FAILED! => %s"
	ViewUnreached  = "fatal: [%s]: UNREACHABLE! => %s"
	ViewIgnoring   = "...ignoring"
	ViewChanged    = "changed"
	ViewOkay       = "ok"
	ViewSkipping   = "skipping"
	ViewFailedItem = "failed"
	ViewIndent     = "    "
	ViewMessage    = "msg"
	ViewInternal   = "_ansible"

	ViewRecapOkay        = "ok"
	ViewRecapChanged     = "changed"
	ViewRecapUnreachable = "unreachable"
	ViewRecapFailed      = "failed"
	ViewRecapSkipped     = "skipped"
	ViewRecapRescued     = "rescued"
	ViewRecapIgnored     = "ignored"
)

var (
	ViewDropped = []string{
		"action",
		"deprecations",
		"diff",
		"exception",
		"failed",
		"ignored",
		"invocation",
		"results",
		"skipped",
		"warnings",
	}
	ViewDebugKept   = []string{"msg", "warnings", "deprecations"}
	ViewDebugAction = []string{
		"ansible.builtin.debug",
		"ansible.legacy.debug",
		"debug",
	}
)
