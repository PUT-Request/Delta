package auth

import "strings"

// timestampMillisThreshold separates second epoch timestamps from millisecond epoch timestamps.
const timestampMillisThreshold int64 = 100_000_000_000

func (credential *Credential) apiKeyValue() (string, bool) {
	if credential.Type == CredentialTypeAPIKey {
		resolved := resolveStoredKey(credential.Key)
		return resolved, resolved != ""
	}
	return "", false
}

func (credential *Credential) hasSecretMaterial() bool {
	if credential.Type == CredentialTypeAPIKey {
		return strings.TrimSpace(credential.Key) != ""
	}
	return false
}
