package refresh_token

import "time"

type RefreshToken struct {
	Signature             string    `gorm:"primaryKey;column:signature"`
	RequestIdentifier     string    `gorm:"column:request_identifier"`
	ClientIdentifier      string    `gorm:"column:client_identifier"`
	AuthenticationSession string    `gorm:"index;column:authentication_session"`
	Scopes                string    `gorm:"column:scopes"`
	GrantedScopes         string    `gorm:"column:granted_scopes"`
	GrantedAudiences      string    `gorm:"column:granted_audiences"`
	Session               string    `gorm:"column:session_data"`
	Form                  string    `gorm:"column:form_data"`
	Active                bool      `gorm:"column:active"`
	RequestTime           time.Time `gorm:"column:request_time"`
	CreateTime            time.Time `gorm:"column:create_time;autoCreateTime"`
}
