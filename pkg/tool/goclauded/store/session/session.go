package session

import "time"

type Session struct {
	Identifier       string     `gorm:"primaryKey;column:identifier"`
	Name             string     `gorm:"column:name"`
	Callsign         *string    `gorm:"uniqueIndex;column:callsign"`
	Topic            string     `gorm:"column:topic"`
	Files            string     `gorm:"column:files"`
	Alias            *string    `gorm:"uniqueIndex;column:alias"`
	Description      string     `gorm:"column:description"`
	Slug             string     `gorm:"column:slug"`
	FirstMessage     string     `gorm:"column:first_message"`
	TurnCount        int        `gorm:"column:turn_count"`
	Lines            int        `gorm:"column:lines"`
	TokenUsage       string     `gorm:"column:token_usage"`
	Model            string     `gorm:"column:model"`
	ContextPercent   int        `gorm:"column:context_percent"`
	ContextWindow    int        `gorm:"column:context_window"`
	WorkDirectory    string     `gorm:"column:work_directory"`
	Branch           string     `gorm:"column:branch"`
	SessionTimestamp string     `gorm:"column:session_timestamp"`
	TimeoutKind      string     `gorm:"column:timeout_kind"`
	LastSeen         time.Time  `gorm:"column:last_seen"`
	LastPromptTime   *time.Time `gorm:"column:last_prompt_time"`
	LastTurnEndTime  *time.Time `gorm:"column:last_turn_end_time"`
	StartTime        time.Time  `gorm:"column:start_time"`
	LastActivityTime time.Time  `gorm:"column:last_activity_time"`
	CloseTime        *time.Time `gorm:"column:close_time"`
	ClosedReason     string     `gorm:"column:closed_reason"`
}
