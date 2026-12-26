package enriched_session

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"

func New(
	i session.Session,
	active bool,
) *Session {
	return &Session{
		Identifier:      i.Identifier,
		Slug:            i.Slug,
		Timestamp:       i.SessionTimestamp,
		LastSeen:        i.LastSeen,
		LastPromptTime:  i.LastPromptTime,
		LastTurnEndTime: i.LastTurnEndTime,
		CloseTime:       i.CloseTime,
		WorkDirectory:   i.WorkDirectory,
		Branch:          i.Branch,
		Lines:           i.Lines,
		Name:            i.Name,
		Alias:           i.AliasValue(),
		Description:     i.Description,
		TurnCount:       i.TurnCount,
		Active:          active,
	}
}
