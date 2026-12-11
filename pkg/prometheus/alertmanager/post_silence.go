package alertmanager

import "time"

func (c *Client) PostSilence(
	identifier string,
	alert string,
	comment string,
	start time.Time,
	end time.Time,
) (string, error) {
	return c.postMatchers(
		identifier,
		silenceMatchers(alert, nil),
		comment,
		start,
		end,
	)
}
