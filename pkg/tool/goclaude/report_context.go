package goclaude

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func reportContext(
	x context.Context,
	c face.Client,
	input *StatusLineInput,
) {
	if input.SessionIdentifier == "" {
		return
	}

	body := client.PostSessionContextJSONRequestBody{
		UsedPercentage: int(input.ContextWindow.UsedPercentage),
	}

	if input.ContextWindow.WindowSize > 0 {
		body.WindowSize = new(input.ContextWindow.WindowSize)
	}

	if input.Model.DisplayName != "" {
		body.Model = new(input.Model.DisplayName)
	}

	if input.RateLimits != nil && input.RateLimits.SevenDay != nil {
		body.SevenDayPercent = new(
			int(input.RateLimits.SevenDay.UsedPercentage),
		)
		body.SevenDayReset = resetEpoch(input.RateLimits.SevenDay.ResetEpoch)
	}

	if input.RateLimits != nil && input.RateLimits.FiveHour != nil {
		body.FiveHourPercent = new(
			int(input.RateLimits.FiveHour.UsedPercentage),
		)
		body.FiveHourReset = resetEpoch(input.RateLimits.FiveHour.ResetEpoch)
	}

	if f := fableScope(input.RateLimits); f != nil && f.Utilization != nil {
		body.FablePercent = new(int(*f.Utilization))
		body.FableReset = fableResetEpoch(f.ResetTime)
	}

	if e := c.PostSessionContext(x, input.SessionIdentifier, body); e != nil {
		return
	}
}
