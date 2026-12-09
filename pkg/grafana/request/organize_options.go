package request

type OrganizeOptions struct {
	Index  map[string]int    `json:"indexByName"`
	Rename map[string]string `json:"renameByName"`
}
