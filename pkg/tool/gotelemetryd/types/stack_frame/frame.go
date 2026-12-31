package stack_frame

type Frame struct {
	Function string `json:"function"`
	Module   string `json:"module"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Own      bool   `json:"own"`
}
