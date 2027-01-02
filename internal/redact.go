// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package internal

import (
	"regexp"
)

// These expressions find the credentials in the dump of an HTTP message: the headers, and the JSON properties.
var (
	secretHeaders = regexp.MustCompile(`(?im)^(authorization|api-key|x-api-key|cookie|set-cookie): [^\r\n]*`)
	secretFields  = regexp.MustCompile(`"(access_token|subject_token|client_secret|secrets?|license_key|key|headers)"\s*:\s*("(?:[^"\\]|\\.)*"|\{(?:"(?:[^"\\]|\\.)*"|[^"}])*\})`)
)

// RedactDump replaces the credentials in the dump of an HTTP request or response.
func RedactDump(dump []byte) []byte {
	dump = secretHeaders.ReplaceAll(dump, []byte("$1: ***"))
	return secretFields.ReplaceAll(dump, []byte(`"$1":"***"`))
}
