package process_tester

import "fmt"

func (p *Tester) Browser(driver int) int {
	p.t.Helper()

	return p.find(
		fmt.Sprintf(
			"webdriver-browser-mach-server-name .*helper\\.%d\\.",
			driver,
		),
	)
}
