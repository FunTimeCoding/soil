package mock_client

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
	"sync"
)

type Client struct {
	Failure     error
	ChannelList []*model.ChannelWithTeamData
	calls       []string
	mutex       sync.Mutex
	Closed      int
	Posted      []*model.Post
	me          *model.User
	post        map[string]*model.Post
	thread      map[string][]*post.Post
	user        map[string]*model.User
	socket      face.MattermostSocketSource
}
