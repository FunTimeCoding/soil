package constant

const (
	EventJob         = "loki.source.kubernetes_events"
	EventKindLabel   = "kind"
	EventNameLabel   = "name"
	EventReasonLabel = "reason"
	PodKind          = "Pod"
	DeploymentKind   = "Deployment"
	NodeKind         = "Node"
	AlertEventCap    = 20
	AlertLineCap     = 40
	AlertLogSuffix   = "/log"
	AlertLogRefresh  = "load, every 60s"
)

const (
	AlertLogsUnnamed     = "This alert names no pod or Kubernetes object, so Loki holds nothing for it."
	AlertEventsEmpty     = "No events in the window."
	AlertLinesEmpty      = "No log lines in the window."
	AlertLogsUnreachable = "Loki did not answer, so the logs are left out."
	AlertEventsTitle     = "Events"
	AlertLinesTitle      = "Log"
)

const EventMessagePattern = `msg=("(?:[^"\\]|\\.)*")`
