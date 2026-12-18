package gmail

import (
	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
)

type Client struct {
	directory  string
	credential *oauth2.Config
	service    *gmail.Service
}
