package constant

import "time"

const (
	ConcernTitle = "Concerns"
	ConcernPath  = "/concern"
	ConcernEvent = "concerns"

	ConcernInterval = time.Minute
	ConcernTimeout  = 5 * time.Second

	ConcernQuery   = "service_concerns > 0"
	UncheckedQuery = "service_concern_unchecked"
	MissingQuery   = "(group by (job) (last_over_time(service_concerns[1d])) or group by (job) (last_over_time(service_concern_unchecked[1d]))) unless (group by (job) (service_concerns) or group by (job) (service_concern_unchecked))"

	JobLabel      = "job"
	InstanceLabel = "instance"

	MaximumCardConcerns = 3

	MissingReason     = "not heard from"
	UnaskedFormat     = "could not be asked: %s"
	UncheckedFormat   = "could not look: %s"
	UnreadFormat      = "Prometheus could not be asked, so this may be out of date: %s"
	ConcernNothing    = "Nothing is waiting for you."
	ConcernPending    = "Not read yet."
	ConcernMoreFormat = "and %d more"
	ConcernDayFormat  = "%d days"
	ConcernToday      = "today"
	ConcernListClass  = "concern-list"
	ConcernAgeClass   = "concern-age"

	ConcernReasonClass = "concern-reason"
)
