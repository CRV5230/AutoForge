package core

import "regexp"

var (
	jsonKeyRe = regexp.MustCompile(`("(?:api_key|apikey|secret|token|password|passwd|credential|authorization|auth_token|access_token|refresh_token|private_key|ssh_key|jwt|bearer)"\s*:\s*")[^"]*(")`)
	headerRe  = regexp.MustCompile(`(?i)(Authorization|X-Api-Key|X-Auth-Token)\s*:\s*[^\n\r]+`)
)

// redactSecrets replaces sensitive values in evidence strings before logging.
func redactSecrets(s string) string {
	s = jsonKeyRe.ReplaceAllString(s, `${1}***REDACTED***${2}`)
	s = headerRe.ReplaceAllString(s, `${1}: ***REDACTED***`)
	return s
}
