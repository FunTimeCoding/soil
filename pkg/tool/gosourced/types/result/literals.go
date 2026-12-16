package result

type Literals struct {
	Type       string   `json:"type"`
	Total      int      `json:"total"`
	OwnPackage int      `json:"own_package"`
	Expected   int      `json:"expected"`
	Groups     []*Group `json:"groups"`
}
