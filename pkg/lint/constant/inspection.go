package constant

import "regexp"

const (
	InspectionConfiguration = "strata/tool/inspection.yaml"
	InspectionProjectPrefix = "file://$PROJECT_DIR$/"
	InspectionExtension     = ".xml"
	InspectionLocation      = " #loc"

	CategoryOpen      = "open"
	CategoryDeclined  = "declined"
	CategoryGenerated = "generated"
	CategoryGone      = "gone"
)

var InspectionMarkup = regexp.MustCompile(`<[^>]+>`)
