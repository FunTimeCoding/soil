package target

import "time"

type Target struct {
	Identifier      string
	Name            string
	LastSeen        time.Time
	TurnCount       int
	LastPromptTime  *time.Time
	LastTurnEndTime *time.Time
	CloseTime       *time.Time
	Labels          map[string][]string
}
