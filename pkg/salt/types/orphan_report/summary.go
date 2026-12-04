package orphan_report

type Summary struct {
	Reached            int `json:"reached"`
	Possible           int `json:"possible"`
	Unreached          int `json:"unreached"`
	Missing            int `json:"missing"`
	UnreachedFiles     int `json:"unreached_files"`
	DanglingStates     int `json:"dangling_states"`
	DanglingFiles      int `json:"dangling_files"`
	DanglingRequisites int `json:"dangling_requisites"`
	Unparsed           int `json:"unparsed"`
	IdleEntries        int `json:"idle_entries"`
	Unrendered         int `json:"unrendered"`
	NeverFires         int `json:"never_fires"`
	Fails              int `json:"fails"`
}
