package constant

import (
	"github.com/funtimecoding/soil/pkg/errors/types/answer"
	"net/http"
)

const (
	ValidationClass    = "validation"
	AmbiguousClass     = "ambiguous"
	NotSelectedClass   = "not_selected"
	NotFoundClass      = "not_found"
	ConflictClass      = "conflict"
	ForbiddenClass     = "forbidden"
	UnavailableClass   = "unavailable"
	UnreachableClass   = "unreachable"
	TimeoutClass       = "timeout"
	DroppedClass       = "dropped"
	NotConfiguredClass = "not_configured"
	ReportedClass      = "reported"
	RemediableClass    = "remediable"
	SuspendedClass     = "suspended"
	AbsentClass        = "absent"
	CallerLeftClass    = "caller_left"
)

const ClassField = "class"

var CarriedClasses = []string{
	ValidationClass,
	AmbiguousClass,
	NotSelectedClass,
	NotFoundClass,
	ConflictClass,
	ForbiddenClass,
}

var Answers = map[string]*answer.Answer{
	ValidationClass:    answer.NewUncaptured(http.StatusBadRequest),
	AmbiguousClass:     answer.NewUncaptured(http.StatusBadRequest),
	NotSelectedClass:   answer.NewUncaptured(http.StatusBadRequest),
	NotFoundClass:      answer.NewUncaptured(http.StatusNotFound),
	ConflictClass:      answer.NewUncaptured(http.StatusConflict),
	ForbiddenClass:     answer.NewUncaptured(http.StatusForbidden),
	UnavailableClass:   answer.NewUncaptured(http.StatusServiceUnavailable),
	UnreachableClass:   answer.NewCaptured(http.StatusServiceUnavailable),
	TimeoutClass:       answer.NewCaptured(http.StatusServiceUnavailable),
	DroppedClass:       answer.NewCaptured(http.StatusServiceUnavailable),
	NotConfiguredClass: answer.NewCaptured(http.StatusInternalServerError),
	ReportedClass:      answer.NewUncaptured(http.StatusBadGateway),
	RemediableClass:    answer.NewUncaptured(http.StatusConflict),
	SuspendedClass:     answer.NewUncaptured(http.StatusServiceUnavailable),
	AbsentClass:        answer.NewUncaptured(http.StatusServiceUnavailable),
	CallerLeftClass:    answer.NewUncaptured(ClientClosedStatus),
}

var UnclassifiedAnswer = answer.NewCaptured(http.StatusInternalServerError)
