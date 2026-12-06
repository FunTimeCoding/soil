package gomaintlog

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/spf13/cobra"
)

func request(o *cobra.Command) client.PostEntryRequest {
	action, e := o.Flags().GetString(constant.ActionFlag)
	cobra.CheckErr(e)
	declared, f := o.Flags().GetString(constant.ActorFlag)
	cobra.CheckErr(f)

	return client.PostEntryRequest{
		Action:      action,
		Actor:       declared,
		System:      optional(o, constant.SystemFlag),
		Service:     optional(o, constant.ServiceFlag),
		Description: optional(o, constant.DescriptionFlag),
	}
}
