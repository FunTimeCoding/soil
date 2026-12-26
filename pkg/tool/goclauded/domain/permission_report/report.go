package permission_report

type Report struct {
	Days     int
	Sessions int
	Prompts  int
	Declined int
	Cleared  int
	Rows     []*Row
}
