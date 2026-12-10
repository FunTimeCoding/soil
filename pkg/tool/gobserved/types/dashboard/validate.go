package dashboard

import "fmt"

func (d *Dashboard) Validate() error {
	if d.Title == "" {
		return fmt.Errorf("dashboard without title: %s", d.Identifier)
	}

	if len(d.Panels) == 0 {
		return fmt.Errorf("dashboard without panels: %s", d.Identifier)
	}

	for _, p := range d.Panels {
		if e := p.Validate(); e != nil {
			return fmt.Errorf("dashboard %s: %w", d.Identifier, e)
		}
	}

	return nil
}
