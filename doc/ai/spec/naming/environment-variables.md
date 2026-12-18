# Environment Variables

Variable names are singular, even when the value is a comma-separated list:
`CREDENTIAL_REVEALED_FIELD`.

A path's suffix says what it points at: `_PATH` names a file and `_DIRECTORY`
a directory. `_FILE` means a value read from that file, as in
`POSTGRES_PASSWORD_FILE`.

Transport and trust are separate variables. `*_INSECURE` selects http over
https and goes to `locator.Environment`; `*_UNTRUSTED` skips certificate
verification and goes to a pool built with `Untrusted()`. An endpoint can need
either or both, which one flag cannot say. Client options split the same way,
`WithInsecure` and `WithUntrusted`.
