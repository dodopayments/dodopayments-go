// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package internal

import (
	"net/http"
	"strings"
	"unicode"
)

// WebhookHeaders returns a copy of the headers of a webhook in the form that the signature check reads. The names can
// have any casing. An HTTP layer can split the signature header at its commas, or join its lines with commas.
func WebhookHeaders(headers http.Header) http.Header {
	res := make(http.Header, len(headers))
	for name, values := range headers {
		for _, value := range values {
			res.Add(name, value)
		}
	}
	// The header is a list of "v1,<base64>" with spaces between them, and base64 has no comma or space.
	parts := strings.FieldsFunc(strings.Join(res.Values("webhook-signature"), " "), func(c rune) bool {
		return c == ',' || unicode.IsSpace(c)
	})
	res.Set("webhook-signature", strings.ReplaceAll(strings.Join(parts, " "), "v1 ", "v1,"))
	return res
}
