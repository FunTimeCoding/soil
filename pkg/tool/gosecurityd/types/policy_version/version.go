package policy_version

type Version struct {
	Version  string   `json:"version"`
	Priority int      `json:"priority"`
	Origins  []string `json:"origins"`
}
