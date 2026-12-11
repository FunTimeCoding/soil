package constant

const (
	FixtureInventoryEntry = `
name: operated
alertmanager:
  host: alertmanager-operated.observability
  port: 9093
  link:
    host: a.example
    secure: true
prometheus:
  host: prometheus-operated.observability
  port: 9090
  own: [tango]
  favourites: [host, alloy]
`
	AlertParameter    = "alert"
	MatchersParameter = "matchers"
	ListAlerts        = "list_alerts"
	ListSilences      = "list_silences"
	CreateSilence     = "create_silence"
	DeleteSilence     = "delete_silence"
	GetStatus         = "get_status"
	AlertmanagerPeer  = "alertmanager"
	PrometheusPeer    = "prometheus"
)
