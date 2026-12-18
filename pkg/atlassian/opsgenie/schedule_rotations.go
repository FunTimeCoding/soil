package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/rotation"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/schedule"
	"github.com/funtimecoding/soil/pkg/errors"
	rawSchedule "github.com/opsgenie/opsgenie-go-sdk-v2/schedule"
)

func (c *Client) ScheduleRotations(x context.Context, v *schedule.Schedule) []*rotation.Rotation {
	result, e := c.userClient.Schedule.ListRotations(
		x,
		&rawSchedule.ListRotationsRequest{
			ScheduleIdentifierType:  rawSchedule.Id,
			ScheduleIdentifierValue: v.Identifier,
		},
	)
	errors.PanicOnError(e)

	return rotation.NewSlice(result.Rotations)
}
