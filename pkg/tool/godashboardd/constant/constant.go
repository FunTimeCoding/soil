package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New("godashboardd", "Homelab dashboard", "godashboardd")

const (
	DashboardTitle = "Dashboard"
	DashboardPath  = "/"
	HeatmapTitle   = "Heatmap"
	HeatmapPath    = "/heatmap"

	BoardUsage           = "Board definition file path"
	BoardFile            = "godashboardd.yaml"
	BoardPathEnvironment = "BOARD_PATH"

	IconHost       = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/png/"
	LabelAttribute = "data-label"

	BoardColumnsVariable = "--board-columns"

	LabelColumn = "label"

	DefaultTailColumns = 4

	PrometheusPeer = "prometheus"
)
