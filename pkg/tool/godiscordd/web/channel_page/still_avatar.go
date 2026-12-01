package channel_page

import (
	"fmt"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
)

func stillAvatar(u *discord.User) string {
	if u.Avatar == nil {
		return u.EffectiveAvatarURL()
	}

	return fmt.Sprintf(constant.StillAvatarLocator, u.ID, *u.Avatar)
}
