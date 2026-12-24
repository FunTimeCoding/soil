package unreached_file

type File struct {
	Path      string   `json:"path"`
	Whole     bool     `json:"whole"`
	Unreached []string `json:"unreached"`
	Kept      []string `json:"kept,omitempty"`
}
