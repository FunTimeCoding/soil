package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/schedule"
)

func (c *Client) Participants(x context.Context, scheduleName string) *schedule.GetOnCallsResult {
	result, e := c.userClient.Schedule.GetOnCalls(
		x,
		&schedule.GetOnCallsRequest{
			ScheduleIdentifier: scheduleName,
			Flat:               new(true),
		},
	)
	errors.Panic(e)

	return result
}
