package constant

const (
	MirrorUser = "oauth2"

	MirrorOccupiedFormat = "%s is not empty and not a clone, refusing to clone into it"
	MirrorForeignFormat  = "%s is a clone of another remote than %s"
	MirrorChangedFormat  = "%s has local changes, refusing to reset it"
	ReferenceSpecFormat  = "+%s:%s"
	UnrelatedFormat      = "%s shares no history with the checked out branch"

	BranchesSpec      = "+refs/heads/*:refs/remotes/origin/*"
	MergeRequestsSpec = "+refs/merge-requests/*/head:refs/remotes/origin/merge-requests/*"

	CommitKind = "commit"
)
