package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) RecordPasskeyUse(x context.Context, p *passkey.Passkey) error {
	return s.database(x).Model(passkey.Stub()).Where(
		map[string]any{"identifier": p.Identifier},
	).Updates(
		map[string]any{
			"user_present":    p.UserPresent,
			"user_verified":   p.UserVerified,
			"backup_eligible": p.BackupEligible,
			"backup_state":    p.BackupState,
			"sign_count":      p.SignCount,
			"clone_warning":   p.CloneWarning,
			"last_use_time":   p.LastUseTime,
		},
	).Error
}
