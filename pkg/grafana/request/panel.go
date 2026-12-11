package request

type Panel struct {
	Identifier         int                 `json:"id"`
	Title              string              `json:"title"`
	Type               string              `json:"type"`
	Position           *Position           `json:"gridPos"`
	Datasource         *Datasource         `json:"datasource"`
	Targets            []*Target           `json:"targets"`
	FieldConfiguration *FieldConfiguration `json:"fieldConfig,omitzero"`
	Options            any                 `json:"options,omitzero"`
	Transformations    []*Transformation   `json:"transformations,omitzero"`
	Panels             []*Panel            `json:"panels,omitzero"`
}
