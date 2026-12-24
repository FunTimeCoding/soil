package decision

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_choice"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
	"time"
)

type Decision struct {
	Identifier    uint                      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Session       string                    `gorm:"column:session;not null;index"`
	Prompt        string                    `gorm:"column:prompt;not null"`
	DefaultAction string                    `gorm:"column:default_action;not null"`
	State         constant.State            `gorm:"column:state;not null;index"`
	InputKind     constant.InputKind        `gorm:"column:input_kind"`
	InputChannel  constant.InputChannel     `gorm:"column:input_channel"`
	Input         string                    `gorm:"column:input"`
	Resolution    constant.Resolution       `gorm:"column:resolution"`
	ClearLine     string                    `gorm:"column:clear_line"`
	Bumped        int                       `gorm:"column:bumped;not null"`
	Frames        []*decision_frame.Frame   `gorm:"many2many:decision_frame;"`
	Choices       []*decision_choice.Choice `gorm:"foreignKey:DecisionIdentifier"`
	Turns         []*decision_turn.Turn     `gorm:"foreignKey:DecisionIdentifier"`
	CreateTime    time.Time                 `gorm:"column:create_time;autoCreateTime"`
	UpdateTime    time.Time                 `gorm:"column:update_time;autoUpdateTime"`
	InputTime     *time.Time                `gorm:"column:input_time"`
	PulseTime     *time.Time                `gorm:"column:pulse_time"`
}
