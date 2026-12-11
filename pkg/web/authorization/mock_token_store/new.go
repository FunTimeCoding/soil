package mock_token_store

import "golang.org/x/oauth2"

func New(token *oauth2.Token) *Store {
	return &Store{token: token}
}
