package constant

const (
	Path = "/concerns"

	Metric          = "service_concerns"
	Help            = "Concerns a service holds, by kind; zero with none, absent while the kind cannot be checked"
	UncheckedMetric = "service_concern_unchecked"
	UncheckedHelp   = "Kinds of concern a service could not check, 1 each"
	KindLabel       = "kind"

	EmptySource        = ""
	UnreadReason       = "not read yet"
	SourceReasonFormat = "%s: %s"

	KindColumn   = "kind"
	SourceColumn = "source"
)
