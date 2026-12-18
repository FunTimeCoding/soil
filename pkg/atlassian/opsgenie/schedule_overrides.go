package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/override"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/schedule"
	"github.com/funtimecoding/soil/pkg/errors"
	rawSchedule "github.com/opsgenie/opsgenie-go-sdk-v2/schedule"
)

func (c *Client) ScheduleOverrides(x context.Context, v *schedule.Schedule) []*override.Override {
	response, e := c.userClient.Schedule.ListScheduleOverride(
		x,
		&rawSchedule.ListScheduleOverrideRequest{
			ScheduleIdentifierType: rawSchedule.Id,
			ScheduleIdentifier:     v.Identifier,
		},
	)
	errors.PanicOnError(e)

	return override.NewSlice(response.ScheduleOverride)
}
