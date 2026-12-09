package passkey_tester

import (
	"crypto/sha256"
	"encoding/binary"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/go-webauthn/webauthn/protocol"
)

func authenticatorRecord(
	origin string,
	flags protocol.AuthenticatorFlags,
	signCount uint32,
) []byte {
	domain := sha256.Sum256([]byte(web.ParseLocator(origin).Hostname()))
	result := append(
		domain[:],
		byte(
			flags|protocol.FlagUserPresent|protocol.FlagUserVerified|
				protocol.FlagBackupEligible|protocol.FlagBackupState,
		),
	)

	return binary.BigEndian.AppendUint32(result, signCount)
}
